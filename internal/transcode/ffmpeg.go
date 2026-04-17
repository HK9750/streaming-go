package transcode

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"streaming-go/internal/models"
)

type ProbeResult struct {
	Width    int
	Height   int
	Duration float64
}

type Profile struct {
	Name      string
	Width     int
	Height    int
	BitrateK  int
	AudioK    int
	Bandwidth int
}

var defaultProfiles = []Profile{
	{Name: "360p", Width: 640, Height: 360, BitrateK: 800, AudioK: 96, Bandwidth: 900000},
	{Name: "720p", Width: 1280, Height: 720, BitrateK: 2800, AudioK: 128, Bandwidth: 3000000},
	{Name: "1080p", Width: 1920, Height: 1080, BitrateK: 5000, AudioK: 192, Bandwidth: 5300000},
}

type FFmpeg struct {
	ffmpegBin  string
	ffprobeBin string
}

func New(ffmpegBin, ffprobeBin string) *FFmpeg {
	return &FFmpeg{ffmpegBin: ffmpegBin, ffprobeBin: ffprobeBin}
}

func (f *FFmpeg) Probe(input string) (ProbeResult, error) {
	cmd := exec.Command(f.ffprobeBin,
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width,height",
		"-show_entries", "format=duration",
		"-show_entries", "stream_tags=rotate",
		"-of", "json",
		input,
	)

	out, err := cmd.Output()
	if err != nil {
		return ProbeResult{}, fmt.Errorf("ffprobe: %w", err)
	}

	var payload struct {
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
			Tags   struct {
				Rotate string `json:"rotate"`
			} `json:"tags"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}

	if err := json.Unmarshal(out, &payload); err != nil {
		return ProbeResult{}, fmt.Errorf("parse ffprobe output: %w", err)
	}

	if len(payload.Streams) == 0 {
		return ProbeResult{}, fmt.Errorf("no video stream found")
	}

	duration, _ := strconv.ParseFloat(payload.Format.Duration, 64)

	width := payload.Streams[0].Width
	height := payload.Streams[0].Height
	rotate, _ := strconv.Atoi(strings.TrimSpace(payload.Streams[0].Tags.Rotate))
	if rotate == 90 || rotate == 270 || rotate == -90 || rotate == -270 {
		width, height = height, width
	}

	return ProbeResult{Width: width, Height: height, Duration: duration}, nil
}

func SelectProfiles(sourceWidth, sourceHeight int) []Profile {
	selected := make([]Profile, 0, len(defaultProfiles))
	for _, profile := range defaultProfiles {
		if profile.Width <= sourceWidth && profile.Height <= sourceHeight {
			selected = append(selected, profile)
		}
	}

	if len(selected) == 0 {
		selected = append(selected, defaultProfiles[0])
	}

	return selected
}

type Output struct {
	MasterRelativePath string
	ThumbnailRelPath   string
	Duration           float64
	Renditions         []models.VideoRendition
}

func (f *FFmpeg) TranscodeVOD(inputPath, outputDir, outputRelDir, thumbnailAbs, thumbnailRel string) (Output, error) {
	probe, err := f.Probe(inputPath)
	if err != nil {
		return Output{}, err
	}

	profiles := SelectProfiles(probe.Width, probe.Height)

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return Output{}, fmt.Errorf("create hls output dir: %w", err)
	}

	renditions := make([]models.VideoRendition, 0, len(profiles))
	for _, profile := range profiles {
		playlistName := profile.Name + ".m3u8"
		segmentPattern := filepath.Join(outputDir, profile.Name+"_%06d.ts")
		playlistAbs := filepath.Join(outputDir, playlistName)
		playlistRel := filepath.ToSlash(filepath.Join(outputRelDir, playlistName))

		args := []string{
			"-y",
			"-i", inputPath,
			"-vf", fmt.Sprintf("scale=w=%d:h=%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2", profile.Width, profile.Height, profile.Width, profile.Height),
			"-c:a", "aac",
			"-ar", "48000",
			"-b:a", fmt.Sprintf("%dk", profile.AudioK),
			"-c:v", "h264",
			"-profile:v", "main",
			"-crf", "20",
			"-g", "48",
			"-keyint_min", "48",
			"-sc_threshold", "0",
			"-b:v", fmt.Sprintf("%dk", profile.BitrateK),
			"-maxrate", fmt.Sprintf("%dk", int(float64(profile.BitrateK)*1.07)),
			"-bufsize", fmt.Sprintf("%dk", profile.BitrateK*2),
			"-hls_time", "4",
			"-hls_playlist_type", "vod",
			"-hls_flags", "independent_segments",
			"-hls_segment_filename", segmentPattern,
			playlistAbs,
		}

		cmd := exec.Command(f.ffmpegBin, args...)
		stderr := bytes.NewBuffer(nil)
		cmd.Stderr = stderr
		if err := cmd.Run(); err != nil {
			return Output{}, fmt.Errorf("ffmpeg transcode %s: %w - %s", profile.Name, err, sanitize(stderr.String()))
		}

		renditions = append(renditions, models.VideoRendition{
			Name:         profile.Name,
			Width:        profile.Width,
			Height:       profile.Height,
			Bandwidth:    profile.Bandwidth,
			Codec:        "avc1.64001f,mp4a.40.2",
			PlaylistPath: playlistRel,
		})
	}

	masterAbs := filepath.Join(outputDir, "master.m3u8")
	masterRel := filepath.ToSlash(filepath.Join(outputRelDir, "master.m3u8"))
	if err := writeMasterPlaylist(masterAbs, renditions); err != nil {
		return Output{}, fmt.Errorf("write master playlist: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(thumbnailAbs), 0o755); err != nil {
		return Output{}, fmt.Errorf("create thumbnail dir: %w", err)
	}

	thumbArgs := []string{
		"-y",
		"-i", inputPath,
		"-ss", "00:00:01",
		"-vframes", "1",
		"-q:v", "2",
		thumbnailAbs,
	}
	thumbCmd := exec.Command(f.ffmpegBin, thumbArgs...)
	thumbStderr := bytes.NewBuffer(nil)
	thumbCmd.Stderr = thumbStderr
	if err := thumbCmd.Run(); err != nil {
		return Output{}, fmt.Errorf("ffmpeg thumbnail: %w - %s", err, sanitize(thumbStderr.String()))
	}

	return Output{
		MasterRelativePath: masterRel,
		ThumbnailRelPath:   filepath.ToSlash(thumbnailRel),
		Duration:           probe.Duration,
		Renditions:         renditions,
	}, nil
}

func writeMasterPlaylist(masterPath string, renditions []models.VideoRendition) error {
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	b.WriteString("#EXT-X-VERSION:3\n")

	for _, rendition := range renditions {
		b.WriteString(fmt.Sprintf("#EXT-X-STREAM-INF:BANDWIDTH=%d,RESOLUTION=%dx%d,CODECS=\"%s\"\n",
			rendition.Bandwidth,
			rendition.Width,
			rendition.Height,
			rendition.Codec,
		))
		b.WriteString(filepath.Base(rendition.PlaylistPath))
		b.WriteString("\n")
	}

	return os.WriteFile(masterPath, []byte(b.String()), 0o644)
}

func sanitize(v string) string {
	v = strings.TrimSpace(v)
	if len(v) > 600 {
		return v[len(v)-600:]
	}
	return v
}
