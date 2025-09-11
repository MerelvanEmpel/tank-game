package game

import (
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/jupiterrider/purego-sdl3/sdl"
)

var (
	sdlLoadWAV               func(file string, spec *sdl.AudioSpec, audioBuf **uint8, audioLen *uint32) bool
	sdlFree                  func(ptr unsafe.Pointer)
	sdlOpenAudioDeviceStream func(devid sdl.AudioDeviceID, spec *sdl.AudioSpec, callback uintptr, userdata unsafe.Pointer) *sdl.AudioStream
	sdlPutAudioStreamData    func(stream *sdl.AudioStream, buf unsafe.Pointer, len int) bool
	sdlPauseAudioDevice      func(dev sdl.AudioDeviceID) bool
	sdlResumeAudioDevice     func(dev sdl.AudioDeviceID) bool
	sdlCloseAudioDevice      func(dev sdl.AudioDeviceID)
	sdlGetAudioStreamDevice  func(stream *sdl.AudioStream) sdl.AudioDeviceID
)

func init() {
	var lib uintptr
	var err error

	lib, err = purego.Dlopen("libSDL3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		lib, err = purego.Dlopen("libSDL3.so", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			lib, err = purego.Dlopen("SDL3", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				panic("failed to load SDL3 library: " + err.Error())
			}
		}
	}

	purego.RegisterLibFunc(&sdlLoadWAV, lib, "SDL_LoadWAV")
	purego.RegisterLibFunc(&sdlFree, lib, "SDL_free")
	purego.RegisterLibFunc(&sdlOpenAudioDeviceStream, lib, "SDL_OpenAudioDeviceStream")
	purego.RegisterLibFunc(&sdlPutAudioStreamData, lib, "SDL_PutAudioStreamData")
	purego.RegisterLibFunc(&sdlPauseAudioDevice, lib, "SDL_PauseAudioDevice")
	purego.RegisterLibFunc(&sdlResumeAudioDevice, lib, "SDL_ResumeAudioDevice")
	purego.RegisterLibFunc(&sdlCloseAudioDevice, lib, "SDL_CloseAudioDevice")
	purego.RegisterLibFunc(&sdlGetAudioStreamDevice, lib, "SDL_GetAudioStreamDevice")
}
