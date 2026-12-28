package service

import (
	"errors"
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
	i2, v1, a0 := 2, 1, 0
	compatible := repo.ChannelWithUpstream{
		RefImageMax: &i2, RefVideoMax: &v1, RefAudioMax: &a0,
	}
	if !channelFitsReferences(compatible, referenceRequirements{images: 2, videos: 1}) {
		t.Fatal("compatible channel rejected within count caps")
	}
	if channelFitsReferences(compatible, referenceRequirements{videos: 1, audios: 1}) {
		t.Fatal("channel accepted audio refs when audio cap is 0")
	}
	legacy := repo.ChannelWithUpstream{}
	if channelFitsReferences(legacy, referenceRequirements{images: 1}) {
		t.Fatal("legacy unknown capability accepted references")
	}
	if !channelFitsReferences(legacy, referenceRequirements{}) {
		t.Fatal("reference-free request should not require capability snapshots")
	}
}

func TestOutputDurationChannelFilter(t *testing.T) {
	strp := func(s string) *string { return &s }
	intp := func(v int) *int { return &v }
	chans := []repo.ChannelWithUpstream{
		{UpstreamModel: "options", DurationMode: strp("options"), DurationOptions: []int64{5, 10}},
		{UpstreamModel: "range", DurationMode: strp("range"), DurationMin: intp(4), DurationMax: intp(12)},
		{UpstreamModel: "none", DurationMode: strp("none")},
		{UpstreamModel: "legacy"},
	}
	got := filterChannelsForDuration(chans, 10)
	if len(got) != 3 || got[0].UpstreamModel != "options" || got[1].UpstreamModel != "range" || got[2].UpstreamModel != "legacy" {
		t.Fatalf("duration 10 filter = %+v", got)
	}
	if got := filterChannelsForDuration(chans, 0); len(got) != len(chans) {
		t.Fatalf("zero duration must not filter, got %d", len(got))
	}
}

func TestChannelDurationUnion(t *testing.T) {
	strp := func(s string) *string { return &s }
	intp := func(v int) *int { return &v }
	existing := &model.ModelConfig{Type: "video", Durations: jsonArray([]string{"8s"})}
	bindings := []model.ChannelModel{
		{DurationMode: strp("options"), DurationOptions: jsonArray([]int64{10, 5, 5})},
		{DurationMode: nil}, // legacy binding → merge existing options
	}
	d := channelDuration("video", existing, bindings)
	if d == nil || d.Mode != "options" || len(d.Options) != 3 || d.Options[0] != 5 || d.Options[1] != 8 || d.Options[2] != 10 {
		t.Fatalf("options union = %+v", d)
	}
	onlyRange := []model.ChannelModel{
		{DurationMode: strp("range"), DurationMin: intp(4), DurationMax: intp(10)},
		{DurationMode: strp("range"), DurationMin: intp(6), DurationMax: intp(15)},
	}
	dr := channelDuration("video", &model.ModelConfig{Type: "video"}, onlyRange)
	if dr == nil || dr.Mode != "range" || *dr.Min != 4 || *dr.Max != 15 {
		t.Fatalf("range union = %+v", dr)
	}
}

func TestValidateRefKeyCountsAndDurationMsg(t *testing.T) {
	m := &model.ModelConfig{MaxReferenceImages: 1, MaxReferenceVideos: 1, MaxReferenceAudios: 0}
	_, _, err := validateRefKeyCounts("u1", []string{"u1/refs/audio/a.wav"}, m)
	var rf *RefFailureError
	if !errors.As(err, &rf) || rf.Reason != "reference_model_unsupported" || rf.RefKind != "audio" {
		t.Fatalf("expected model unsupported audio failure, got %v (%+v)", err, rf)
	}
	_, _, err = validateRefKeyCounts("u1", []string{"u1/refs/image/a.png", "u1/refs/image/b.png"}, m)
	if !errors.As(err, &rf) || rf.Reason != "reference_count_exceeded" || rf.Msg != "参考图片最多 1 个" {
		t.Fatalf("expected count exceeded failure, got %v (%+v)", err, rf)
	}
	if got := refDurationExceededMsg("video", 4.0005, 4); got != "参考视频总时长超过上限 4 秒，超出不足 1 毫秒" {
		t.Fatalf("less-than-1ms msg = %q", got)
	}
	if got := refDurationExceededMsg("video", 5.25, 4); got != "参考视频总时长 5.25 秒超过上限 4 秒" {
		t.Fatalf("over-limit msg = %q", got)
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

func TestFilterChannelsForQuality(t *testing.T) {
	mk := func(id string, qualities []string) repo.ChannelWithUpstream {
		c := repo.ChannelWithUpstream{UpstreamModel: "up"}
		c.Channel.ID = id
		c.Qualities = qualities
		return c
	}
	both := mk("a", []string{"1K", "2K"})
	only1K := mk("b", []string{"1K"})
	unknown := mk("c", nil)
	got := filterChannelsForQuality([]repo.ChannelWithUpstream{both, only1K, unknown}, "2K")
	if len(got) != 2 || got[0].Channel.ID != "a" || got[1].Channel.ID != "c" {
		t.Fatalf("2K routing = %+v", got)
	}
	if got := filterChannelsForQuality([]repo.ChannelWithUpstream{both, only1K}, ""); len(got) != 2 {
		t.Fatalf("empty tier must not filter, got %d", len(got))
	}
	if routeQuality("text", "按次") != "" {
		t.Fatal("text must not be tier-routed")
	}
	if routeQuality("image", "2K") != "2K" {
		t.Fatal("image quality must route")
	}
}

func TestUnionChannelQualities(t *testing.T) {
	bind := func(qualities ...string) model.ChannelModel {
		return model.ChannelModel{Qualities: jsonArray(qualities)}
	}
	// 并集：上游新增档位出现、删除档位消失；已有顺序保持，新档位追加。
	got := unionChannelQualities([]string{"1K", "2K"}, []model.ChannelModel{bind("2K", "4K"), bind("2K")})
	if len(got) != 2 || got[0] != "2K" || got[1] != "4K" {
		t.Fatalf("union = %v", got)
	}
	// 有绑定还没有快照（NULL）时不删除任何已有档位。
	raw := model.ChannelModel{}
	got = unionChannelQualities([]string{"1K", "2K"}, []model.ChannelModel{raw, bind("2K")})
	if len(got) != 2 || got[0] != "1K" || got[1] != "2K" {
		t.Fatalf("unknown binding must keep existing tiers, got %v", got)
	}
}

func TestPruneSyncedTierPrices(t *testing.T) {
	existing := &model.ModelConfig{
		Resolutions: jsonArray([]string{"1K", "2K"}),
		Prices:      datatypes.JSONMap{"1K": 2.0, "2K": 4.0, "old": 9.0},
		PricesAgent: datatypes.JSONMap{"1K": 1.0, "2K": 3.0},
	}
	patch := map[string]any{}
	// 同步后 1K 被上游移除：1K 与孤儿档 old 的定价都清除，2K 保留。
	pruned := pruneSyncedTierPrices(patch, existing, []string{"2K"})
	if pruned != 3 { // prices 1K+old，agent 1K（两张表独立计数）
		t.Fatalf("pruned = %d", pruned)
	}
	prices := patch["prices"].(datatypes.JSONMap)
	if len(prices) != 1 {
		t.Fatalf("prices left = %v", prices)
	}
	if _, ok := prices["2K"]; !ok {
		t.Fatalf("2K price must survive: %v", prices)
	}
	agent := patch["prices_agent"].(datatypes.JSONMap)
	if len(agent) != 1 {
		t.Fatalf("agent prices left = %v", agent)
	}
	// 无变化时不写定价键。
	patch2 := map[string]any{}
	if n := pruneSyncedTierPrices(patch2, existing, []string{"1K", "2K", "4K"}); n != 1 { // only orphan 'old'
		t.Fatalf("orphan-only prune = %d", n)
	}
}
