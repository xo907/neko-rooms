package types

import (
	"fmt"
	"strconv"
	"strings"
)

// neko v3 has no settings for bitrate and frame rate, only whole pipelines.
// Without one it ignores the chosen codec as well, and its default encoder
// may not go below a high quality: with motion on screen it sends many times
// the bitrate it aims for. Rooms therefore always get a pipeline made from
// their settings, unless they bring their own.

const (
	defaultVideoBitrate = 3072 // kbit/s
	defaultVideoFPS     = 30

	// what the pipeline was made from, to read the settings back
	envVideoBitrate = "NEKO_ROOMS_VIDEO_BITRATE"
	envVideoMaxFPS  = "NEKO_ROOMS_VIDEO_MAX_FPS"
)

// videoFPS is the frame rate to encode: the screen's, or less when capped
func (settings *RoomSettings) videoFPS() int {
	fps := defaultVideoFPS
	if _, rate, ok := strings.Cut(settings.Screen, "@"); ok {
		if n, err := strconv.Atoi(rate); err == nil && n > 0 {
			fps = n
		}
	}
	if settings.VideoMaxFPS > 0 && settings.VideoMaxFPS < fps {
		fps = settings.VideoMaxFPS
	}
	return fps
}

// videoPipeline is a low latency gstreamer pipeline for the settings, empty
// for codecs neko should handle itself.
func (settings *RoomSettings) videoPipeline() string {
	bitrate := settings.VideoBitrate
	if bitrate <= 0 {
		bitrate = defaultVideoBitrate
	}
	fps := settings.videoFPS()
	// neko does not answer keyframe requests of browsers, after a lost packet
	// the picture only recovers with the next one. Two seconds at most.
	keyframes := fps * 2

	var encoder string
	switch strings.ToUpper(settings.VideoCodec) {
	case "", "VP8":
		// two threads: more wait for each other by spinning, on a busy machine
		// four take twice the CPU and deliver fewer frames.
		// max-quantizer is what lets the encoder keep to the bitrate, buffers
		// are in ms, max-intra-bitrate keeps keyframes from clogging the line
		encoder = fmt.Sprintf("vp8enc name=encoder target-bitrate=%d end-usage=cbr cpu-used=8 threads=2 deadline=1 lag-in-frames=0 "+
			"error-resilient=partitions undershoot=95 buffer-size=600 buffer-initial-size=400 buffer-optimal-size=500 "+
			"max-intra-bitrate=450 keyframe-max-dist=%d min-quantizer=4 max-quantizer=63", bitrate*1000, keyframes)
	case "VP9":
		encoder = fmt.Sprintf("vp9enc name=encoder target-bitrate=%d end-usage=cbr cpu-used=8 threads=4 deadline=1 lag-in-frames=0 "+
			"row-mt=true tile-columns=2 undershoot=95 buffer-size=600 buffer-initial-size=400 buffer-optimal-size=500 "+
			"max-intra-bitrate=450 keyframe-max-dist=%d min-quantizer=4 max-quantizer=63", bitrate*1000, keyframes)
	case "H264":
		encoder = fmt.Sprintf("video/x-raw,format=I420 ! x264enc name=encoder threads=4 bitrate=%d vbv-buf-capacity=600 key-int-max=%d "+
			"bframes=0 byte-stream=true tune=zerolatency speed-preset=ultrafast ! "+
			"video/x-h264,stream-format=byte-stream,profile=constrained-baseline", bitrate, keyframes)
	default:
		return ""
	}

	// the queue holds one frame and makes the capture wait: a busy machine
	// skips frames before spending CPU on them, and delay can not build up.
	// Dropping them here instead wastes the capture and makes motion uneven.
	return fmt.Sprintf("ximagesrc display-name={display} show-pointer=true use-damage=false ! video/x-raw,framerate=%d/1 ! "+
		"videoconvert ! queue max-size-buffers=1 max-size-bytes=0 max-size-time=0 ! %s ! appsink name=appsink", fps, encoder)
}

// ownVideoPipeline reports whether the room brings its own pipeline
func (settings *RoomSettings) ownVideoPipeline() bool {
	return settings.VideoPipeline != "" ||
		settings.Envs["NEKO_CAPTURE_VIDEO_PIPELINE"] != "" ||
		settings.Envs["NEKO_CAPTURE_VIDEO_PIPELINES"] != ""
}
