//go:build js

package main

import (
	"fmt"
)

type Font_WebGL2 struct {
	*ttfGlyphs
	windowWidth  float32
	windowHeight float32
	color        color
	blendEq      BlendEquation
	blendSrc     BlendFunc
	blendDst     BlendFunc
	shaderPalFX  ShaderPalFX
	customShader CustomShaderRenderData
}

type FontRenderer_WebGL2 struct {
	shaderProgram *ShaderProgram_WebGL2
	vao           uint32
	vbo           uint32
}

// Sets up shaders, VAO, and VBO
func (r *FontRenderer_WebGL2) Init(renderer interface{}) {
	var err error
	r.shaderProgram, err = renderer.(*Renderer_WebGL2).newShaderProgram(vertexFontShader, fragmentFontShader, "Font Shader")
	chk(err)
	r.shaderProgram.RegisterUniforms("textColor", "resolution", "tex", "palAdd", "palMul", "palGray", "palHue", "palScroll", "palNeg")
	r.shaderProgram.RegisterAttributes("vert", "vertTexCoord")

	// Configure VAO/VBO for texture quads
	r.vao = glGenVertexArray()
	r.vbo = glGenBuffer()
	glBindVertexArray(r.vao)
	glBindBuffer(gl_ARRAY_BUFFER, r.vbo)

	// Pre-allocate for maximum batch size
	glBufferDataSize(gl_ARRAY_BUFFER, MaxFontBatchSize*6*4*4, gl_DYNAMIC_DRAW)

	// Configure attributes
	vLoc := uint32(r.shaderProgram.attributes["vert"])
	glEnableVertexAttribArray(vLoc)
	glVertexAttribPointer(vLoc, 2, gl_FLOAT, false, 4*4, 0)

	tLoc := uint32(r.shaderProgram.attributes["vertTexCoord"])
	glEnableVertexAttribArray(tLoc)
	glVertexAttribPointer(tLoc, 2, gl_FLOAT, false, 4*4, 2*4)

	// Unbind for safety
	glBindVertexArray(0)
	glBindBuffer(gl_ARRAY_BUFFER, 0)
}

// Builds the font structure
func (r *FontRenderer_WebGL2) LoadFont(file string, scale int32, windowWidth, windowHeight float32) (Font, error) {
	glyphs, err := loadTtfGlyphs(file, scale, 32)
	if err != nil {
		return nil, err
	}
	f := &Font_WebGL2{ttfGlyphs: glyphs}
	f.SetColor(1.0, 1.0, 1.0, 1.0) //set default white
	f.SetPalFX(NewShaderPalFX())
	//set screen resolution
	f.UpdateResolution(windowWidth, windowHeight)
	return f, nil
}

// Sets the color used when drawing the text
func (f *Font_WebGL2) SetColor(red float32, green float32, blue float32, alpha float32) {
	f.color.r = red
	f.color.g = green
	f.color.b = blue
	f.color.a = alpha
}

// Sets how Printf blends the text when blending is on.
func (f *Font_WebGL2) SetBlending(eq BlendEquation, src, dst BlendFunc) {
	f.blendEq, f.blendSrc, f.blendDst = eq, src, dst
}

func (f *Font_WebGL2) SetPalFX(state ShaderPalFX) {
	f.shaderPalFX = state
}

func (f *Font_WebGL2) SetCustomShader(shader CustomShaderRenderData) {
	f.customShader = shader
}

func (f *Font_WebGL2) UpdateResolution(windowWidth, windowHeight float32) {
	f.windowWidth = windowWidth
	f.windowHeight = windowHeight
}

func (r *FontRenderer_WebGL2) SetFontPipeline() {
	mr := gfx.(*Renderer_WebGL2)

	// Do nothing if we were already using the font shader
	if mr.program == r.shaderProgram.program {
		return
	}

	mr.ChangeProgram(r.shaderProgram.program)

	// Bind VAO
	glBindVertexArray(r.vao)

	// We need to bind VBO here as well
	glBindBuffer(gl_ARRAY_BUFFER, r.vbo)
}

// Draws a string to the screen, formatted like printf
func (f *Font_WebGL2) Printf(x, y float32, xscl, yscl float32, spacingXAdd float32,
	align int32, blend bool, window [4]int32,
	rxadd float32, rot Rotation, projectionMode int32, fLength float32, rcx, rcy float32,
	fs string, argv ...interface{}) error {

	text := fmt.Sprintf(fs, argv...)
	indices := []rune(text)
	r := gfx.(*Renderer_WebGL2)
	fr := gfxFont.(*FontRenderer_WebGL2)

	if len(indices) == 0 {
		return nil
	}

	// Activate corresponding render state
	program := fr.shaderProgram
	custom := false
	if f.customShader.name != "" {
		if id, ok := r.customShaderMap[f.customShader.name]; ok {
			if shader, ok := r.customShaders[id]; ok {
				program = shader
				custom = true
			}
		}
	}
	if custom {
		// Like SetFontPipeline, but with the custom program. The glyph data lives in the font's VAO and VBO
		r.currentProgram = program
		r.ChangeProgram(program.program)
		glBindVertexArray(fr.vao)
		glBindBuffer(gl_ARRAY_BUFFER, fr.vbo)
	} else {
		fr.SetFontPipeline()
	}

	// Buffer to store vertex data for multiple glyphs
	batchSize := Min(MaxFontBatchSize, int32(len(indices)))
	if custom {
		batchSize = 1
	}
	batchVertices := make([]float32, 0, batchSize*6*4)

	//setup blending mode
	if blend {
		r.EnableBlending(f.blendEq, f.blendSrc, f.blendDst)
	} else {
		r.DisableBlending()
	}

	//restrict drawing to a certain part of the window
	r.EnableScissor(window[0], window[1], window[2], window[3])

	// Setup Custom Shader
	if custom {
		w, h := f.windowWidth, f.windowHeight
		proj := gfx.OrthographicProjectionMatrix(0, w, h, 0, -1, 1)
		identity := []float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
		r.SetUniformMatrix("projection", proj[:])
		r.SetUniformMatrix("modelview", identity)

		r.SetUniformISub(program.uniforms["tex"], 0) // Glyph atlas stays on unit 0
		r.SetUniformI("isFlat", 0)
		r.SetUniformI("isRgba", 1)
		r.SetUniformI("supersample", 0)
		r.SetUniformI("mask", 0)
		r.SetUniformI("isTrapez", 0)
		r.SetUniformI("useQuad", 0)
		r.SetUniformI("neg", int(Btoi(f.shaderPalFX.neg)))
		r.SetUniformF("alpha", f.color.a)
		r.SetUniformFv("add", f.shaderPalFX.add[:])
		mult := []float32{f.shaderPalFX.mult[0] * f.color.r, f.shaderPalFX.mult[1] * f.color.g, f.shaderPalFX.mult[2] * f.color.b}
		r.SetUniformFv("mult", mult)
		r.SetUniformF("gray", f.shaderPalFX.gray)
		r.SetUniformF("hue", f.shaderPalFX.hue)
		r.SetUniformF("scroll", f.shaderPalFX.scroll)
		r.SetUniformFv("tint", []float32{0, 0, 0, 0})

		// Same engine-provided values RenderSprite gives custom shaders
		if f.customShader.tex1 != nil {
			gfx.SetTexture("tex1", f.customShader.tex1)
		}
		if f.customShader.tex2 != nil {
			gfx.SetTexture("tex2", f.customShader.tex2)
		}
		f.customShader.setUniforms()
	} else {
		// Set texture location
		r.SetUniformISub(program.uniforms["tex"], 0)

		//set text color
		r.SetUniformFSub(program.uniforms["textColor"], f.color.r, f.color.g, f.color.b, f.color.a)

		// Set PalFX uniforms
		r.SetUniformFSub(program.uniforms["palAdd"], f.shaderPalFX.add[0], f.shaderPalFX.add[1], f.shaderPalFX.add[2])
		r.SetUniformFSub(program.uniforms["palMul"], f.shaderPalFX.mult[0], f.shaderPalFX.mult[1], f.shaderPalFX.mult[2])
		r.SetUniformFSub(program.uniforms["palGray"], f.shaderPalFX.gray)
		r.SetUniformFSub(program.uniforms["palHue"], f.shaderPalFX.hue)
		r.SetUniformFSub(program.uniforms["palScroll"], f.shaderPalFX.scroll)
		r.SetUniformISub(program.uniforms["palNeg"], int32(Btoi(f.shaderPalFX.neg)))

		//set screen resolution
		r.SetUniformFSub(program.uniforms["resolution"], f.windowWidth, f.windowHeight)
	}

	// Use glyphs made for the on-screen size, k scales them back to font units
	rscl := yscl
	if rscl == 0 {
		rscl = xscl
	}
	gs := f.rasterFont(rscl)
	k := float32(f.scale) / float32(gs.scale)
	gxscl, gyscl := xscl*k, yscl*k

	//calculate alignment position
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
	textureID := int32(-1)
	spacing := spacingXAdd * xscl
	renderedAny := false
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

		if (int32(len(batchVertices)/24) >= batchSize || (textureID != -1 && textureID != int32(ch.textureID))) && !custom {
			// Render the current batch
			f.renderGlyphBatch(batchVertices, gs.textures[textureID])
			// Clear the batch buffers
			batchVertices = batchVertices[:0]
		}
		textureID = int32(ch.textureID)

		if renderedAny {
			x += spacing
		}

		//calculate position and size for current rune
		//padding := float32(2)
		xpos := x + float32(ch.bearingH)*gxscl
		//ypos := y - (float32(ch.height-ch.bearingV)-padding)*scale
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

		batchVertices = append(batchVertices,
			x1, y1, ch.uv[2], ch.uv[1],
			x2, y2, ch.uv[0], ch.uv[1],
			x3, y3, ch.uv[0], ch.uv[3],

			x3, y3, ch.uv[0], ch.uv[3],
			x4, y4, ch.uv[2], ch.uv[3],
			x1, y1, ch.uv[2], ch.uv[1],
		)
		// Now advance cursors for next glyph (note that advance is number of 1/64 pixels)
		x += float32((ch.advance >> 6)) * gxscl // Bitshift by 6 to get value in pixels (2^6 = 64 (divide amount of 1/64th pixels by 64 to get amount of pixels))
		renderedAny = true
		if custom {
			f.renderGlyph(batchVertices, ch.texture)
			// Clear the batch buffers
			batchVertices = batchVertices[:0]
		}
	}

	// Render any remaining glyphs in the batch
	if len(batchVertices) > 0 {
		f.renderGlyphBatch(batchVertices, gs.textures[textureID])
	}

	// The next sprite can reuse the same shader without switching programs.
	if custom {
		glBindVertexArray(r.spriteVAO)
	}
	// Disable scissor just in case
	r.DisableScissor()

	return nil
}

// Helper function to render a batch of glyphs
func (f *Font_WebGL2) renderGlyphBatch(vertices []float32, page *TextureAtlas) {
	fr := gfxFont.(*FontRenderer_WebGL2)

	glBindBuffer(gl_ARRAY_BUFFER, fr.vbo)
	glBufferSubData(gl_ARRAY_BUFFER, 0, slice32ToBytes(vertices))

	gfx.(*Renderer_WebGL2).SetActiveTexture0()
	glBindTexture(gl_TEXTURE_2D, page.texture.(*Texture_WebGL2).handle)
	glDrawArrays(gl_TRIANGLES, 0, int32(len(vertices))/4)
}

func (f *Font_WebGL2) renderGlyph(vertices []float32, texture Texture) {
	fr := gfxFont.(*FontRenderer_WebGL2)

	glBindBuffer(gl_ARRAY_BUFFER, fr.vbo)
	glBufferSubData(gl_ARRAY_BUFFER, 0, slice32ToBytes(vertices))
	gfx.SetTexture("tex", texture)
	glDrawArrays(gl_TRIANGLES, 0, int32(len(vertices))/4)
}

func (r *FontRenderer_WebGL2) ReleaseFontPipeline() {
	glBindVertexArray(0)
	glBindBuffer(gl_ARRAY_BUFFER, 0)
}
