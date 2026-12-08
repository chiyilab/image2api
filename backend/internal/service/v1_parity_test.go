package service

import (
	"testing"

	"backend/internal/model"
	"backend/internal/repo"
	"gorm.io/datatypes"
)

func testModel(kind string, qualities []string, prices map[string]any) *model.ModelConfig {
	return &model.ModelConfig{
		Type:        kind,
		Resolutions: jsonArray(qualities),
		Prices:      datatypes.JSONMap(prices),
	}
}

func TestSellableQualitiesPartialPricing(t *testing.T) {
	m := testModel("image", []string{"2K", "1K"}, map[string]any{"1K": float64(7), "2K": float64(0)})
	if got := SellableQualities(m); len(got) != 1 || got[0] != "1K" {
		t.Fatalf("partial image qualities = %v", got)
	}
	delete(m.Prices, "1K")
	if ModelSellable(m) {
		t.Fatal("model with no normal-priced tier is sellable")
	}
}

func TestSellableQualitiesKindRules(t *testing.T) {
	video := testModel("video", []string{"720p"}, map[string]any{"720p": float64(2)})
	if ModelSellable(video) {
		t.Fatal("video without duration spec is sellable")
	}
	video.Durations = jsonArray([]string{"5s"})
	if !ModelSellable(video) {
		t.Fatal("video with one priced tier and duration spec is not sellable")
	}

	text := testModel("text", []string{"按次"}, map[string]any{"按次": float64(3)})
	if got := SellableQualities(text); len(got) != 1 || got[0] != "按次" {
		t.Fatalf("single-tier text qualities = %v", got)
	}
	text.Resolutions = jsonArray([]string{"按次", "高级"})
	text.Prices["高级"] = float64(5)
	if ModelSellable(text) {
		t.Fatal("ambiguous multi-tier text model is sellable")
	}
}

func TestChannelFitsReferences(t *testing.T) {
	i2, v1, vsec10, a0, asec0 := 2, 1, 10, 0, 0
	compatible := repo.ChannelWithUpstream{
		RefImageMax: &i2, RefVideoMax: &v1, RefVideoSecMax: &vsec10,
		RefAudioMax: &a0, RefAudioSecMax: &asec0,
	}
	req := referenceRequirements{images: 2, videos: 1, videoSeconds: 9.999999999999998}
	if !channelFitsReferences(compatible, req) {
		t.Fatal("compatible channel rejected within duration tolerance")
	}
	req.videoSeconds = 10.1
	if channelFitsReferences(compatible, req) {
		t.Fatal("channel accepted video seconds above its cap")
	}
	legacy := repo.ChannelWithUpstream{}
	if channelFitsReferences(legacy, referenceRequirements{images: 1}) {
		t.Fatal("legacy unknown capability accepted references")
	}
	if !channelFitsReferences(legacy, referenceRequirements{}) {
		t.Fatal("reference-free request should not require capability snapshots")
	}
}

func TestJobStatusWireParity(t *testing.T) {
	if got := JobStatus(&model.EventLog{Status: "pending"}); got != "running" {
		t.Fatalf("pending wire status = %q", got)
	}
	if got := JobStatus(&model.EventLog{Status: "success"}); got != "succeeded" {
		t.Fatalf("success wire status = %q", got)
	}
	if got := JobStatus(&model.EventLog{Status: "failed"}); got != "failed" {
		t.Fatalf("failed wire status = %q", got)
	}
}

func TestReferenceMimeProtocolAllowlist(t *testing.T) {
	for kind, mime := range map[string]string{
		"image": "image/png",
		"video": "video/quicktime",
		"audio": "audio/x-wav",
	} {
		if !presignRefMimeOK(kind, mime) {
			t.Fatalf("%s/%s should be accepted", kind, mime)
		}
	}
	for _, mime := range []string{"audio/mpeg", "audio/mp3", "audio/ogg"} {
		if presignRefMimeOK("audio", mime) {
			t.Fatalf("%s should be rejected", mime)
		}
	}
}
