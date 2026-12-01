package types

import (
	"slices"
	"strings"
	"testing"

	"github.com/m1k1o/neko-rooms/internal/config"
)

func envOf(env []string, key string) (string, bool) {
	for _, e := range env {
		if k, v, _ := strings.Cut(e, "="); k == key {
			return v, true
		}
	}
	return "", false
}

func TestVideoPipelineRoundTrip(t *testing.T) {
	for _, codec := range []string{"VP8", "VP9", "H264"} {
		in := RoomSettings{Screen: "1280x720@30", VideoCodec: codec, AudioCodec: "OPUS", VideoBitrate: 2500, VideoMaxFPS: 24}
		env := in.toEnvV3(&config.Room{}, PortSettings{FrontendPort: 8080})

		p, ok := envOf(env, "NEKO_CAPTURE_VIDEO_PIPELINE")
		if !ok || !strings.Contains(p, "framerate=24/1") || !strings.Contains(p, "bitrate=2500") || strings.Contains(p, "leaky") {
			t.Fatalf("%s: pipeline %q", codec, p)
		}

		if codec == "VP8" && !strings.Contains(p, "threads=2 ") {
			t.Fatalf("VP8 threads spin, keep them at two: %q", p)
		}

		var out RoomSettings
		if err := out.fromEnvV3(env); err != nil {
			t.Fatal(err)
		}
		if out.VideoPipeline != "" || out.VideoBitrate != 2500 || out.VideoMaxFPS != 24 || out.VideoCodec != codec {
			t.Fatalf("%s: read back %+v", codec, out)
		}
		for k := range out.Envs {
			if strings.HasPrefix(k, "NEKO_ROOMS_") {
				t.Fatalf("%s leaks into envs", k)
			}
		}
		// recreating the room gives the same environment
		if again := out.toEnvV3(&config.Room{}, PortSettings{FrontendPort: 8080}); func() bool { p2, _ := envOf(again, "NEKO_CAPTURE_VIDEO_PIPELINE"); return p2 != p }() {
			t.Fatalf("%s: pipeline changed when recreated", codec)
		}
	}
}

func TestVideoPipelineOwn(t *testing.T) {
	in := RoomSettings{Screen: "1280x720@30", VideoCodec: "VP8", AudioCodec: "OPUS", VideoPipeline: "mine"}
	env := in.toEnvV3(&config.Room{}, PortSettings{})
	if !slices.Contains(env, "NEKO_CAPTURE_VIDEO_PIPELINE=mine") {
		t.Fatal("own pipeline lost")
	}
	var out RoomSettings
	if err := out.fromEnvV3(env); err != nil || out.VideoPipeline != "mine" {
		t.Fatalf("own pipeline not read back: %v %q", err, out.VideoPipeline)
	}

	in = RoomSettings{Screen: "1280x720@30", VideoCodec: "VP8", AudioCodec: "OPUS", Envs: map[string]string{"NEKO_CAPTURE_VIDEO_PIPELINES": "{}"}}
	if _, ok := envOf(in.toEnvV3(&config.Room{}, PortSettings{}), "NEKO_CAPTURE_VIDEO_PIPELINE"); ok {
		t.Fatal("generated pipeline next to the room's own pipelines")
	}

	in = RoomSettings{Screen: "1280x720@30", VideoCodec: "AV1", AudioCodec: "OPUS"}
	if _, ok := envOf(in.toEnvV3(&config.Room{}, PortSettings{}), "NEKO_CAPTURE_VIDEO_PIPELINE"); ok {
		t.Fatal("pipeline for a codec without one")
	}
}

func TestVideoFPS(t *testing.T) {
	for _, c := range []struct {
		screen   string
		max, fps int
	}{{"1280x720@30", 0, 30}, {"1280x720@60", 30, 30}, {"1280x720@30", 60, 30}, {"1280x720@60", 0, 60}, {"", 0, 30}} {
		s := RoomSettings{Screen: c.screen, VideoMaxFPS: c.max}
		if got := s.videoFPS(); got != c.fps {
			t.Errorf("%+v: got %d", c, got)
		}
	}
}
