//go:build !js

package main

import (
	"container/list"
	"fmt"
	"runtime"
	"unsafe"

	vk "github.com/Eiton/vulkan"
)

type Font_VK struct {
	*ttfGlyphs
	vao          uint32
	vbo          uint32
	program      uint32
	color        color
	blendEq      BlendEquation
	blendSrc     BlendFunc
	blendDst     BlendFunc
	shaderPalFX  ShaderPalFX
	resolution   [2]float32
	descriptors  map[*TextureAtlas]vk.DescriptorSet
	customShader CustomShaderRenderData
}

type FontRenderer_VK struct {
	device          vk.Device
	program         *VulkanProgramInfo
	descriptorPools []vk.DescriptorPool
	freeDescriptors list.List
	coveragePalTex  Texture
}

func (r *FontRenderer_VK) Init(rendererVk interface{}) {
	renderer := rendererVk.(*Renderer_VK)
	r.device = renderer.device
	program := &VulkanProgramInfo{}
	var err error
	VertShader, err := staticFiles.ReadFile("shaders/font.vert.spv")
	if err != nil {
		panic(err)
	}
	VertShader2 := make([]uint32, len(VertShader)/4)
	vk.Memcopy(unsafe.Pointer(unsafe.SliceData(VertShader2)), VertShader)
	vertShader, err := renderer.CreateShader(renderer.device, VertShader2)
	if err != nil {
		panic(err)
	}
	defer vk.DestroyShaderModule(renderer.device, vertShader, nil)

	FragShader, err := staticFiles.ReadFile("shaders/font.frag.spv")
	if err != nil {
		panic(err)
	}
	FragShader2 := make([]uint32, len(FragShader)/4)
	vk.Memcopy(unsafe.Pointer(unsafe.SliceData(FragShader2)), FragShader)
	fragShader, err := renderer.CreateShader(renderer.device, FragShader2)
	if err != nil {
		panic(err)
	}
	defer vk.DestroyShaderModule(renderer.device, fragShader, nil)
	shaderStages := []vk.PipelineShaderStageCreateInfo{
		{
			SType:  vk.StructureTypePipelineShaderStageCreateInfo,
			Stage:  vk.ShaderStageVertexBit,
			Module: vertShader,
			PName:  "main\x00",
		},
		{
			SType:  vk.StructureTypePipelineShaderStageCreateInfo,
			Stage:  vk.ShaderStageFragmentBit,
			Module: fragShader,
			PName:  "main\x00",
		},
	}
	pushConstantRanges := []vk.PushConstantRange{
		// resolution
		{
			StageFlags: vk.ShaderStageFlags(vk.ShaderStageVertexBit),
			Offset:     4 * 16,
			Size:       4 * 2,
		},
		// textColor + PalFX constants
		{
			StageFlags: vk.ShaderStageFlags(vk.ShaderStageFragmentBit),
			Offset:     0,
			Size:       4 * 16,
		},
	}

	samplerLayoutBinding := []vk.DescriptorSetLayoutBinding{
		{
			Binding:            0,
			DescriptorCount:    1,
			DescriptorType:     vk.DescriptorTypeCombinedImageSampler,
			PImmutableSamplers: nil,
			StageFlags:         vk.ShaderStageFlags(vk.ShaderStageFragmentBit),
		},
	}
	layoutInfo := vk.DescriptorSetLayoutCreateInfo{
		SType:        vk.StructureTypeDescriptorSetLayoutCreateInfo,
		BindingCount: 1,
		PBindings:    samplerLayoutBinding,
	}
	var descriptorSetLayout vk.DescriptorSetLayout
	vk.CreateDescriptorSetLayout(renderer.device, &layoutInfo, nil, &descriptorSetLayout)
	program.descriptorSetLayouts = append(program.descriptorSetLayouts, descriptorSetLayout)

	pipelineLayoutCreateInfo := vk.PipelineLayoutCreateInfo{
		SType:                  vk.StructureTypePipelineLayoutCreateInfo,
		SetLayoutCount:         1,
		PSetLayouts:            []vk.DescriptorSetLayout{descriptorSetLayout},
		PushConstantRangeCount: 2,
		PPushConstantRanges:    pushConstantRanges,
	}
	var pipelineLayout vk.PipelineLayout
	vk.CreatePipelineLayout(renderer.device, &pipelineLayoutCreateInfo, nil, &pipelineLayout)
	program.pipelineLayout = pipelineLayout
	dynamicStates := []vk.DynamicState{
		vk.DynamicStateViewport,
		vk.DynamicStateScissor,
	}
	viewportState := vk.PipelineViewportStateCreateInfo{
		SType:         vk.StructureTypePipelineViewportStateCreateInfo,
		ViewportCount: 1,
		ScissorCount:  1,
	}
	dynamicState := vk.PipelineDynamicStateCreateInfo{
		SType:             vk.StructureTypePipelineDynamicStateCreateInfo,
		DynamicStateCount: uint32(len(dynamicStates)),
		PDynamicStates:    dynamicStates,
	}
	inputAssemblyState := vk.PipelineInputAssemblyStateCreateInfo{
		SType:                  vk.StructureTypePipelineInputAssemblyStateCreateInfo,
		Topology:               vk.PrimitiveTopologyTriangleList,
		PrimitiveRestartEnable: vk.False,
	}
	vertexInputBindings := []vk.VertexInputBindingDescription{{
		Binding:   0,
		Stride:    4 * 4, // 4 = sizeof(float32)
		InputRate: vk.VertexInputRateVertex,
	}}
	vertexInputAttributes := []vk.VertexInputAttributeDescription{{
		Binding:  0,
		Location: 0,
		Format:   vk.FormatR32g32Sfloat,
		Offset:   0,
	}, {
		Binding:  0,
		Location: 1,
		Format:   vk.FormatR32g32Sfloat,
		Offset:   8,
	}}
	vertexInputState := vk.PipelineVertexInputStateCreateInfo{
		SType:                           vk.StructureTypePipelineVertexInputStateCreateInfo,
		VertexBindingDescriptionCount:   uint32(len(vertexInputBindings)),
		PVertexBindingDescriptions:      vertexInputBindings,
		VertexAttributeDescriptionCount: uint32(len(vertexInputAttributes)),
		PVertexAttributeDescriptions:    vertexInputAttributes,
	}
	sampleMask := []vk.SampleMask{vk.SampleMask(vk.MaxUint32)}
	msaa := sys.msaa
	if msaa <= 0 {
		msaa = 1
	}
	multisampleState := vk.PipelineMultisampleStateCreateInfo{
		SType:                 vk.StructureTypePipelineMultisampleStateCreateInfo,
		RasterizationSamples:  vk.SampleCountFlagBits(msaa),
		SampleShadingEnable:   vk.False,
		PSampleMask:           sampleMask,
		MinSampleShading:      1,
		AlphaToCoverageEnable: 0,
		AlphaToOneEnable:      0,
	}
	rasterState := vk.PipelineRasterizationStateCreateInfo{
		SType:                   vk.StructureTypePipelineRasterizationStateCreateInfo,
		DepthClampEnable:        vk.False,
		RasterizerDiscardEnable: vk.False,
		PolygonMode:             vk.PolygonModeFill,
		CullMode:                vk.CullModeFlags(vk.CullModeNone),
		FrontFace:               vk.FrontFaceClockwise,
		DepthBiasEnable:         vk.False,
		DepthBiasConstantFactor: 0,
		DepthBiasClamp:          0,
		DepthBiasSlopeFactor:    0,
		LineWidth:               1,
	}
	depthStencilState := vk.PipelineDepthStencilStateCreateInfo{
		SType:             vk.StructureTypePipelineDepthStencilStateCreateInfo,
		DepthTestEnable:   vk.False,
		DepthWriteEnable:  vk.False,
		StencilTestEnable: vk.False,
	}

	// Pipeline 0 has no blending. The others cover every blend state sprites use,
	// so text with a set alpha blends the same way.
	type blendState struct {
		op       vk.BlendOp
		src, dst vk.BlendFactor
		key      VulkanBlendState
	}
	blends := []blendState{{op: vk.BlendOpAdd, src: vk.BlendFactorOne, dst: vk.BlendFactorZero}}
	ops := map[BlendEquation]vk.BlendOp{BlendAdd: vk.BlendOpAdd, BlendReverseSubtract: vk.BlendOpReverseSubtract}
	factors := map[BlendFunc]vk.BlendFactor{BlendOne: vk.BlendFactorOne, BlendSrcAlpha: vk.BlendFactorSrcAlpha, BlendZero: vk.BlendFactorZero,
		BlendOneMinusSrcAlpha: vk.BlendFactorOneMinusSrcAlpha}
	for _, op := range []BlendEquation{BlendAdd, BlendReverseSubtract} {
		for _, src := range []BlendFunc{BlendOne, BlendSrcAlpha, BlendZero} {
			for _, dst := range []BlendFunc{BlendOneMinusSrcAlpha, BlendOne, BlendZero} {
				blends = append(blends, blendState{ops[op], factors[src], factors[dst], VulkanBlendState{op: op, src: src, dst: dst}})
			}
		}
	}
	attachmentStates := make([]vk.PipelineColorBlendAttachmentState, len(blends))
	colorBlendStates := make([]vk.PipelineColorBlendStateCreateInfo, len(blends))
	pipelineCreateInfos := make([]vk.GraphicsPipelineCreateInfo, len(blends))
	pipelineIndexMap := map[interface{}]int{}
	for i, blend := range blends {
		attachmentStates[i] = vk.PipelineColorBlendAttachmentState{
			ColorWriteMask: vk.ColorComponentFlags(
				vk.ColorComponentRBit | vk.ColorComponentGBit |
					vk.ColorComponentBBit | vk.ColorComponentABit,
			),
			BlendEnable:         vk.True,
			SrcColorBlendFactor: blend.src,
			DstColorBlendFactor: blend.dst,
			ColorBlendOp:        blend.op,
			SrcAlphaBlendFactor: vk.BlendFactorOne,
			DstAlphaBlendFactor: vk.BlendFactorZero,
			AlphaBlendOp:        vk.BlendOpAdd,
		}
		colorBlendStates[i] = vk.PipelineColorBlendStateCreateInfo{
			SType:           vk.StructureTypePipelineColorBlendStateCreateInfo,
			LogicOpEnable:   vk.False,
			LogicOp:         vk.LogicOpCopy,
			AttachmentCount: 1,
			PAttachments:    []vk.PipelineColorBlendAttachmentState{attachmentStates[i]},
		}
		pipelineCreateInfos[i] = vk.GraphicsPipelineCreateInfo{
			SType:               vk.StructureTypeGraphicsPipelineCreateInfo,
			StageCount:          2, // vert + frag
			PStages:             shaderStages,
			PVertexInputState:   &vertexInputState,
			PInputAssemblyState: &inputAssemblyState,
			PViewportState:      &viewportState,
			PRasterizationState: &rasterState,
			PMultisampleState:   &multisampleState,
			PColorBlendState:    &colorBlendStates[i],
			PDynamicState:       &dynamicState,
			Layout:              program.pipelineLayout,
			RenderPass:          renderer.mainRenderPass[0].renderPass,
			PDepthStencilState:  &depthStencilState,
		}
		if i > 0 {
			pipelineIndexMap[blend.key] = i
		}
	}
	pipelines := make([]vk.Pipeline, len(pipelineCreateInfos))
	err = vk.Error(vk.CreateGraphicsPipelines(renderer.device,
		renderer.pipelineCache, uint32(len(pipelineCreateInfos)), pipelineCreateInfos, nil, pipelines))
	if err != nil {
		err = fmt.Errorf("vk.CreateGraphicsPipelines failed with %s", err)
		panic(err)
	}
	program.pipelines = pipelines
	program.pipelineIndexMap = pipelineIndexMap
	r.program = program

	poolSize := []vk.DescriptorPoolSize{
		{
			Type:            vk.DescriptorTypeCombinedImageSampler,
			DescriptorCount: 1000,
		},
	}
	poolInfo := vk.DescriptorPoolCreateInfo{
		SType:         vk.StructureTypeDescriptorPoolCreateInfo,
		PoolSizeCount: 1,
		PPoolSizes:    poolSize,
		MaxSets:       1000,
	}
	var descriptorPool vk.DescriptorPool
	err = vk.Error(vk.CreateDescriptorPool(renderer.device, &poolInfo, nil, &descriptorPool))
	if err != nil {
		err = fmt.Errorf("vk.CreateDescrriptorPool failed with %s", err)
		panic(err)
	}
	r.descriptorPools = append(r.descriptorPools, descriptorPool)

	descriptorSets := make([]vk.DescriptorSet, 1000)
	layouts := make([]vk.DescriptorSetLayout, 0, 1000)
	for i := 0; i < int(1000); i++ {
		layouts = append(layouts, descriptorSetLayout)
	}
	allocInfo := vk.DescriptorSetAllocateInfo{
		SType:              vk.StructureTypeDescriptorSetAllocateInfo,
		DescriptorPool:     descriptorPool,
		DescriptorSetCount: 1000,
		PSetLayouts:        layouts,
	}
	err = vk.Error(vk.AllocateDescriptorSets(renderer.device, &allocInfo, &descriptorSets[0]))
	if err != nil {
		err = fmt.Errorf("vk.AllocateDescriptorSets failed with %s", err)
		panic(err)
	}
	for i := range descriptorSets {
		r.freeDescriptors.PushBack(descriptorSets[i])
	}
}

func (r *FontRenderer_VK) LoadFont(file string, scale int32, windowWidth, windowHeight float32) (Font, error) {
	glyphs, err := loadTtfGlyphs(file, scale, 8)
	if err != nil {
		return nil, err
	}
	f := &Font_VK{ttfGlyphs: glyphs}
	f.descriptors = make(map[*TextureAtlas]vk.DescriptorSet)
	f.SetColor(1.0, 1.0, 1.0, 1.0) //set default white
	f.SetPalFX(NewShaderPalFX())
	f.UpdateResolution(windowWidth, windowHeight)

	runtime.SetFinalizer(f, func(f *Font_VK) {
		for _, set := range f.descriptors {
			r.freeDescriptors.PushBack(set)
		}
	})
	return f, nil
}

// Returns the descriptor set of a glyph page, made the first time the page is drawn
func (f *Font_VK) pageDescriptor(page *TextureAtlas) vk.DescriptorSet {
	if set, ok := f.descriptors[page]; ok {
		return set
	}
	r := gfxFont.(*FontRenderer_VK)
	descriptorSet := r.freeDescriptors.Remove(r.freeDescriptors.Front()).(vk.DescriptorSet)
	f.descriptors[page] = descriptorSet
	imageInfo := []vk.DescriptorImageInfo{
		{
			ImageLayout: vk.ImageLayoutShaderReadOnlyOptimal,
			ImageView:   page.texture.(*Texture_VK).imageView,
			Sampler:     gfx.(*Renderer_VK).spriteSamplers[1],
		},
	}

	descriptorWrites := []vk.WriteDescriptorSet{
		{
			SType:           vk.StructureTypeWriteDescriptorSet,
			DstSet:          descriptorSet,
			DstBinding:      0,
			DstArrayElement: 0,
			DescriptorCount: 1,
			DescriptorType:  vk.DescriptorTypeCombinedImageSampler,
			PImageInfo:      imageInfo,
		},
	}
	vk.UpdateDescriptorSets(r.device, uint32(len(descriptorWrites)), descriptorWrites, 0, nil)
	return descriptorSet
}

func (f *Font_VK) SetColor(red float32, green float32, blue float32, alpha float32) {
	f.color.r = red
	f.color.g = green
	f.color.b = blue
	f.color.a = alpha
	return
}

// Sets how Printf blends the text when blending is on.
func (f *Font_VK) SetBlending(eq BlendEquation, src, dst BlendFunc) {
	f.blendEq, f.blendSrc, f.blendDst = eq, src, dst
}

func (f *Font_VK) SetPalFX(state ShaderPalFX) {
	f.shaderPalFX = state
}

func (f *Font_VK) SetCustomShader(shader CustomShaderRenderData) {
	f.customShader = shader
}

func (f *Font_VK) UpdateResolution(windowWidth, windowHeight float32) {
	f.resolution[0] = windowWidth
	f.resolution[1] = windowHeight
	return
}

func (f *Font_VK) Printf(x, y float32, xscl, yscl float32, spacingXAdd float32, align int32, blend bool, window [4]int32,
	rxadd float32, rot Rotation, projectionMode int32, fLength float32, rcx, rcy float32,
	fs string, argv ...interface{}) error {
	if f.customShader.name != "" {
		r := gfx.(*Renderer_VK)
		if id, ok := r.customShaderMap[f.customShader.name]; ok {
			if _, ok := r.customPrograms[id]; ok {
				return f.printfCustom(x, y, xscl, yscl, spacingXAdd, align, blend, window,
					rxadd, rot, projectionMode, fLength, rcx, rcy, fs, argv...)
			}
		}
	}

	r := gfx.(*Renderer_VK)
	switchedProgram := r.VKState.boundProgram != gfxFont.(*FontRenderer_VK).program
	r.VKState.boundProgram = gfxFont.(*FontRenderer_VK).program
	r.VKState.currentProgram = gfxFont.(*FontRenderer_VK).program

	text := fmt.Sprintf(fs, argv...)
	indices := []rune(text)

	if len(indices) == 0 {
		return nil
	}

	// Buffer to store vertex data for multiple glyphs
	vertexData := make([]float32, 0, len(indices)*24)
	//setup blending mode
	pipelineIndex := 0
	if blend {
		pipelineIndex = gfxFont.(*FontRenderer_VK).program.pipelineIndexMap[VulkanBlendState{op: f.blendEq, src: f.blendSrc, dst: f.blendDst}]
	}
	pipeline := gfxFont.(*FontRenderer_VK).program.pipelines[pipelineIndex]
	if switchedProgram || pipeline != r.VKState.currentPipeline {
		r.VKState.currentPipeline = pipeline
		vk.CmdBindPipeline(r.commandBuffers[0], vk.PipelineBindPointGraphics, pipeline)
	}
	if switchedProgram {
		bufferIndex := int(r.vertexBufferOffset) / int(r.vertexBuffers[0].size)
		if r.vertexBufferOffset > 0 && int(r.vertexBufferOffset)%int(r.vertexBuffers[0].size) == 0 {
			bufferIndex -= 1
		}
		vk.CmdBindVertexBuffers(r.commandBuffers[0], 0, 1, []vk.Buffer{r.vertexBuffers[bufferIndex].buffer}, []vk.DeviceSize{0})
	}
	//restrict drawing to a certain part of the window
	viewports := []vk.Viewport{{
		MinDepth: 0.0,
		MaxDepth: 1.0,
		X:        0,
		Y:        0,
		Width:    float32(sys.scrrect[2]),
		Height:   float32(sys.scrrect[3]),
	}}
	scissors := []vk.Rect2D{{
		Offset: vk.Offset2D{
			X: int32(Max(int(window[0]), 0)),
			//Y: int32(int(sys.scrrect[3]) - int(window[3]) - Max(int(window[1]), 0)),
			Y: int32(Max(int(window[1]), 0)),
		},
		Extent: vk.Extent2D{
			Width:  uint32(window[2]),
			Height: uint32(window[3]),
		},
	}}
	vk.CmdSetViewport(r.commandBuffers[0], 0, 1, viewports)
	vk.CmdSetScissor(r.commandBuffers[0], 0, 1, scissors)
	color := f.color
	palAddGray := [4]float32{f.shaderPalFX.add[0], f.shaderPalFX.add[1], f.shaderPalFX.add[2], f.shaderPalFX.gray}
	palMulHue := [4]float32{f.shaderPalFX.mult[0], f.shaderPalFX.mult[1], f.shaderPalFX.mult[2], f.shaderPalFX.hue}
	palNegPad := [4]float32{float32(Btoi(f.shaderPalFX.neg)), f.shaderPalFX.scroll, 0, 0}
	resolution := f.resolution
	vk.CmdPushConstants(r.commandBuffers[0], gfxFont.(*FontRenderer_VK).program.pipelineLayout, vk.ShaderStageFlags(vk.ShaderStageFragmentBit), 0, 4*4, unsafe.Pointer(&color))
	vk.CmdPushConstants(r.commandBuffers[0], gfxFont.(*FontRenderer_VK).program.pipelineLayout, vk.ShaderStageFlags(vk.ShaderStageFragmentBit), 4*4, 4*4, unsafe.Pointer(&palAddGray[0]))
	vk.CmdPushConstants(r.commandBuffers[0], gfxFont.(*FontRenderer_VK).program.pipelineLayout, vk.ShaderStageFlags(vk.ShaderStageFragmentBit), 8*4, 4*4, unsafe.Pointer(&palMulHue[0]))
	vk.CmdPushConstants(r.commandBuffers[0], gfxFont.(*FontRenderer_VK).program.pipelineLayout, vk.ShaderStageFlags(vk.ShaderStageFragmentBit), 12*4, 4*4, unsafe.Pointer(&palNegPad[0]))
	vk.CmdPushConstants(r.commandBuffers[0], gfxFont.(*FontRenderer_VK).program.pipelineLayout, vk.ShaderStageFlags(vk.ShaderStageVertexBit), 16*4, 4*2, unsafe.Pointer(&resolution[0]))
	// Use glyphs made for the on-screen size, k scales them back to font units
	rscl := yscl
	if rscl == 0 {
		rscl = xscl
	}
	gs := f.rasterFont(rscl)
	k := float32(f.scale) / float32(gs.scale)
	gxscl, gyscl := xscl*k, yscl*k

	alignScale := xscl
	if alignScale == 0 {
		alignScale = yscl
	}
	if align == 0 {
		x -= gs.widthRunes(indices, alignScale*k, spacingXAdd*alignScale) * 0.5
	} else if align < 0 {
		x -= gs.widthRunes(indices, alignScale*k, spacingXAdd*alignScale)
	}
	needsTransform := rxadd != 0 || !rot.IsZero()
	spacing := spacingXAdd * xscl
	renderedAny := false
	firstVertex := uint32(r.vertexBufferOffset%r.vertexBuffers[0].size) / 16
	numVerticesToDraw := uint32(0)
	descriptorSetIndex := -1

	batchSize := (int(r.vertexBuffers[0].size) - (int(r.vertexBufferOffset) % int(r.vertexBuffers[0].size))) / 4
	batchSize = batchSize - (batchSize % 24)
	// Iterate through all characters in string
	for i := range indices {

		//get rune
		runeIndex := indices[i]

		//find rune in fontChar list
		ch, ok := gs.fontChar[runeIndex]

		//load missing runes in batches of 32
		if !ok {
			low := runeIndex - (runeIndex % 32)
			gs.GenerateGlyphs(low, low+31)
			ch, ok = gs.fontChar[runeIndex]
		}

		//skip runes that are not in font character range
		if !ok {
			//fmt.Printf("%c %d\n", runeIndex, runeIndex)
			continue
		}

		if int(ch.textureID) != descriptorSetIndex {
			if numVerticesToDraw > 0 {
				vk.CmdDraw(r.commandBuffers[0], numVerticesToDraw, 1, firstVertex, 0)
				firstVertex += numVerticesToDraw
				numVerticesToDraw = 0
			}
			descriptorSetIndex = int(ch.textureID)
			descriptorSet := f.pageDescriptor(gs.textures[descriptorSetIndex])
			vk.CmdBindDescriptorSets(r.commandBuffers[0], vk.PipelineBindPointGraphics, gfxFont.(*FontRenderer_VK).program.pipelineLayout, 0, 1, []vk.DescriptorSet{descriptorSet}, 0, nil)
		}

		if renderedAny {
			x += spacing
		}

		//calculate position and size for current rune
		xpos := x + float32(ch.bearingH)*gxscl
		ypos := y - float32(ch.height-ch.bearingV)*gyscl
		w := float32(ch.width) * gxscl
		h := float32(ch.height) * gyscl

		x1, y1 := xpos+w, ypos
		x2, y2 := xpos, ypos
		x3, y3 := xpos, ypos+h
		x4, y4 := xpos+w, ypos+h
		if needsTransform {
			x1, y1, x2, y2, x3, y3, x4, y4 = transformTextQuad(
				x1, y1, x2, y2, x3, y3, x4, y4,
				rxadd, rot, projectionMode, fLength, rcx, rcy,
			)
		}

		vertexData = append(vertexData,
			x1, f.resolution[1]-y1, ch.uv[2], ch.uv[1],
			x2, f.resolution[1]-y2, ch.uv[0], ch.uv[1],
			x3, f.resolution[1]-y3, ch.uv[0], ch.uv[3],

			x3, f.resolution[1]-y3, ch.uv[0], ch.uv[3],
			x4, f.resolution[1]-y4, ch.uv[2], ch.uv[3],
			x1, f.resolution[1]-y1, ch.uv[2], ch.uv[1],
		)

		numVerticesToDraw += 6

		// Now advance cursors for next glyph (note that advance is number of 1/64 pixels)
		x += float32((ch.advance >> 6)) * gxscl // Bitshift by 6 to get value in pixels (2^6 = 64 (divide amount of 1/64th pixels by 64 to get amount of pixels))
		renderedAny = true

		if len(vertexData) >= batchSize {
			gfx.SetVertexData(vertexData...)
			vertexData = vertexData[:0]
			vk.CmdDraw(r.commandBuffers[0], numVerticesToDraw, 1, firstVertex, 0)
			firstVertex = 0
			numVerticesToDraw = 0
			batchSize = int(r.vertexBuffers[0].size) / 4
			batchSize = batchSize - (batchSize % 24)
		}
	}
	if len(vertexData) > 0 {
		gfx.SetVertexData(vertexData...)
	}
	if numVerticesToDraw > 0 {
		vk.CmdDraw(r.commandBuffers[0], numVerticesToDraw, 1, firstVertex, 0)
	}
	return nil
}

// Draws text through the sprite pipeline using a custom shader, instead of the font pipeline
func (f *Font_VK) printfCustom(x, y float32, xscl, yscl float32, spacingXAdd float32, align int32,
	blend bool, window [4]int32, rxadd float32, rot Rotation, projectionMode int32, fLength float32,
	rcx, rcy float32, fs string, argv ...interface{}) error {

	text := fmt.Sprintf(fs, argv...)
	indices := []rune(text)
	if len(indices) == 0 {
		return nil
	}

	// Palette that turns the atlas coverage (index 0-255) into white with that alpha
	fr := gfxFont.(*FontRenderer_VK)
	if fr.coveragePalTex == nil {
		pal := make([]uint32, 256)
		for i := range pal {
			pal[i] = 0x00FFFFFF | uint32(i)<<24
		}
		fr.coveragePalTex = NewTextureFromPalette(pal)
	}

	// Must come before anything that depends on the current program (e.g. the param push constants)
	gfx.SetSpritePipeline(f.customShader.name)

	if blend {
		gfx.EnableBlending(f.blendEq, f.blendSrc, f.blendDst)
	} else {
		gfx.DisableBlending()
	}
	gfx.EnableScissor(window[0], window[1], window[2], window[3])

	// Same projection as the GL branch: origin at the top, Y going down
	resW, resH := float32(f.resolution[0]), float32(f.resolution[1])
	proj := gfx.OrthographicProjectionMatrix(0, resW, resH, 0, -1, 1)
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	gfx.SetUniformMatrix("projection", proj[:])
	gfx.SetUniformMatrix("modelview", identity[:])
	gfx.SetUniformF("x1x2x4x3", 0, 0, 0, 0)

	gfx.SetUniformI("isFlat", 0)
	gfx.SetUniformI("isRgba", 0) // Atlas is 8-bit: go through the palette path
	gfx.SetTexture("pal", fr.coveragePalTex)
	gfx.SetUniformI("mask", 0)
	gfx.SetUniformI("isTrapez", 0)
	gfx.SetUniformI("neg", int(Btoi(f.shaderPalFX.neg)))
	gfx.SetUniformF("alpha", f.color.a)
	gfx.SetUniformFv("add", f.shaderPalFX.add[:])
	mult := [3]float32{
		f.shaderPalFX.mult[0] * f.color.r,
		f.shaderPalFX.mult[1] * f.color.g,
		f.shaderPalFX.mult[2] * f.color.b,
	}
	gfx.SetUniformFv("mult", mult[:])
	gfx.SetUniformF("gray", f.shaderPalFX.gray)
	gfx.SetUniformF("hue", f.shaderPalFX.hue)
	gfx.SetUniformF("scroll", f.shaderPalFX.scroll)
	gfx.SetUniformFv("tint", []float32{0, 0, 0, 0})
	if f.customShader.tex1 != nil {
		gfx.SetTexture("tex1", f.customShader.tex1)
	}
	if f.customShader.tex2 != nil {
		gfx.SetTexture("tex2", f.customShader.tex2)
	}
	f.customShader.setUniforms()

	// Use glyphs made for the on-screen size, k scales them back to font units
	rscl := yscl
	if rscl == 0 {
		rscl = xscl
	}
	gs := f.rasterFont(rscl)
	k := float32(f.scale) / float32(gs.scale)
	gxscl, gyscl := xscl*k, yscl*k

	alignScale := xscl
	if alignScale == 0 {
		alignScale = yscl
	}
	if align == 0 {
		x -= gs.widthRunes(indices, alignScale*k, spacingXAdd*alignScale) * 0.5
	} else if align < 0 {
		x -= gs.widthRunes(indices, alignScale*k, spacingXAdd*alignScale)
	}
	needsTransform := rxadd != 0 || !rot.IsZero()
	spacing := spacingXAdd * xscl
	renderedAny := false

	for _, runeIndex := range indices {
		ch, ok := gs.fontChar[runeIndex]
		if !ok {
			low := runeIndex - (runeIndex % 32)
			gs.GenerateGlyphs(low, low+31)
			ch, ok = gs.fontChar[runeIndex]
		}
		if !ok {
			continue
		}

		if renderedAny {
			x += spacing
		}

		xpos := x + float32(ch.bearingH)*gxscl
		ypos := y - float32(ch.height-ch.bearingV)*gyscl
		gw := float32(ch.width) * gxscl
		gh := float32(ch.height) * gyscl

		x1, y1 := xpos+gw, ypos
		x2, y2 := xpos, ypos
		x3, y3 := xpos, ypos+gh
		x4, y4 := xpos+gw, ypos+gh
		if needsTransform {
			x1, y1, x2, y2, x3, y3, x4, y4 = transformTextQuad(
				x1, y1, x2, y2, x3, y3, x4, y4,
				rxadd, rot, projectionMode, fLength, rcx, rcy,
			)
		}

		gfx.SetTexture("tex", ch.texture)

		// Triangle strip: top-left, top-right, bottom-left, bottom-right
		verts := [16]float32{
			x2, y2, ch.uv[0], ch.uv[1],
			x1, y1, ch.uv[2], ch.uv[1],
			x3, y3, ch.uv[0], ch.uv[3],
			x4, y4, ch.uv[2], ch.uv[3],
		}
		gfx.SetVertexData(verts[:]...)
		gfx.RenderQuad()

		x += float32(ch.advance>>6) * gxscl
		renderedAny = true
	}

	gfx.DisableScissor()
	return nil
}
