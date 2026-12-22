module github.com/openkakutou/game/native

go 1.26.7

require (
	github.com/go-gl/gl v0.0.0-20260331235117-4566fea9a276
	github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0
	github.com/openkakutou/character v0.31.0
	github.com/openkakutou/engine/v2 v2.86.0
	github.com/openkakutou/fnt v0.3.0
	github.com/openkakutou/lifebar v0.9.0
	github.com/openkakutou/screenpack v0.10.0
	github.com/openkakutou/sff v0.10.3
	github.com/openkakutou/snd v0.7.2
	github.com/openkakutou/stage v0.24.0
	github.com/veandco/go-sdl2 v0.4.40
	golang.org/x/image v0.48.0
)

require (
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/tailscale/hujson v0.0.0-20260727124030-b80ff77dac4f // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	gopkg.in/ini.v1 v1.67.0 // indirect
)

replace github.com/openkakutou/engine/v2 => /home/neolao/workspace/kakutou/engine
