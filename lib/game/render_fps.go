package game

//type FPSRenderer struct {
//	font  *render.Font
//	color common.Color
//
//	tickStart uint64
//	counter   uint64
//
//	texture *sdl.Texture
//	rect    sdl.Rect
//}
//
//func NewFPSRenderer(font *render.Font, color common.Color) *FPSRenderer {
//	return &FPSRenderer{
//		font:  font,
//		color: color,
//	}
//}
//
//func (f *FPSRenderer) Render(renderer *sdl.Renderer) error {
//	defer func() {
//		f.counter++
//	}()
//
//	if f.texture == nil {
//		err := f.renderNewTexture(renderer)
//		if err != nil {
//			return fmt.Errorf("error while rendering new texture: %w", err)
//		}
//	}
//
//	tick := sdl.GetTicks()
//	if tick > f.tickStart+1000 {
//		err := f.renderNewTexture(renderer)
//		if err != nil {
//			return fmt.Errorf("error while rendering new texture: %w", err)
//		}
//		f.counter = 0
//		f.tickStart = tick
//	}
//
//	var viewport sdl.Rect
//	sdl.GetRenderViewport(renderer, &viewport)
//	rectText := common.NewRect(viewport.W-f.rect.W-5, 5, f.rect.W, f.rect.H)
//	rectBg := rectText.Grow(5)
//
//	sdl.SetRenderDrawColor(renderer, 0, 64, 128, 128)
//	sdl.RenderFillRect(renderer, rectBg.ToSDLFRect())
//
//	//sdl.Render
//	//renderer.Copy(f.texture, nil, rectText.ToSDLFRect())
//
//	return nil
//}
//
//func (f *FPSRenderer) renderNewTexture(renderer *sdl.Renderer) error {
//	//surface, err := f.font.RenderTexture(fmt.Sprintf("FPS: %d", f.counter), f.color)
//	//if err != nil {
//	//	return fmt.Errorf("error while rendering fps: %w", err)
//	//}
//	//defer surface.Free()
//	//
//	//f.rect = surface.ClipRect
//	//
//	//if f.texture != nil {
//	//	err = f.texture.Destroy()
//	//	if err != nil {
//	//		return fmt.Errorf("error while destroying texture: %w", err)
//	//	}
//	//}
//	//
//	//f.texture, err = renderer.CreateTextureFromSurface(surface)
//	//if err != nil {
//	//	return fmt.Errorf("error while creating texture from surface: %w", err)
//	//}
//
//	return nil
//}
//
//func (f *FPSRenderer) RenderLayer() float64 {
//	return 1000
//}
