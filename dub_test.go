package cambai

import (
	json "encoding/json"
	reflect "reflect"
	testing "testing"
)

func TestEndToEndDubbingRequestPayloadAgenticFields(t *testing.T) {
	prompt := "Keep the tone formal."
	emptyPrompt := ""
	for _, test := range []struct {
		name   string
		mode   *EndToEndDubbingRequestPayloadMode
		prompt *string
	}{
		{name: "omitted"},
		{name: "standard", mode: EndToEndDubbingRequestPayloadModeStandard.Ptr()},
		{name: "agentic", mode: EndToEndDubbingRequestPayloadModeAgentic.Ptr(), prompt: &prompt},
		{name: "empty prompt", mode: EndToEndDubbingRequestPayloadModeAgentic.Ptr(), prompt: &emptyPrompt},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := &EndToEndDubbingRequestPayload{
				VideoURL:        "https://example.com/video.mp4",
				SourceLanguage:  LanguagesEnUs,
				TargetLanguages: []Languages{LanguagesHiIn},
				Mode:            test.mode,
				Prompt:          test.prompt,
			}
			data, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			var body map[string]interface{}
			if err := json.Unmarshal(data, &body); err != nil {
				t.Fatal(err)
			}
			mode, hasMode := body["mode"]
			if test.mode == nil {
				if hasMode {
					t.Fatalf("mode must be omitted: %s", data)
				}
			} else if mode != string(*test.mode) {
				t.Fatalf("mode = %v, want %s", mode, *test.mode)
			}
			prompt, hasPrompt := body["prompt"]
			if test.prompt == nil {
				if hasPrompt {
					t.Fatalf("prompt must be omitted: %s", data)
				}
			} else if prompt != *test.prompt {
				t.Fatalf("prompt = %v, want %s", prompt, *test.prompt)
			}
			if body["video_url"] != request.VideoURL || body["target_languages"] == nil {
				t.Fatalf("existing fields missing: %s", data)
			}
		})
	}
}

func TestEndToEndDubbingRequestPayloadMode(t *testing.T) {
	for _, mode := range []EndToEndDubbingRequestPayloadMode{
		EndToEndDubbingRequestPayloadModeStandard,
		EndToEndDubbingRequestPayloadModeAgentic,
	} {
		got, err := NewEndToEndDubbingRequestPayloadModeFromString(string(mode))
		if err != nil || got != mode || *got.Ptr() != mode {
			t.Fatalf("mode %q: got %q, error %v", mode, got, err)
		}
	}
	if _, err := NewEndToEndDubbingRequestPayloadModeFromString("unknown"); err == nil {
		t.Fatal("expected invalid mode error")
	}
}

func TestAgenticDubbingStatusMessage(t *testing.T) {
	for _, input := range []string{
		`{"status":"PENDING"}`,
		`{"status":"SUCCESS","run_id":42}`,
		`{"status":"ERROR","message":{"side":"agent","detail":"Translation failed","agent":{"status":"failed"}}}`,
		`{"status":"ERROR","run_id":42,"message":{"side":"run","detail":"Render failed","agent":{"status":"completed"}}}`,
		`{"status":"ERROR","message":{"side":null,"detail":"Unknown failure","agent":{}}}`,
		`{"status":"ERROR","message":"Standard dubbing failed"}`,
	} {
		t.Run(input, func(t *testing.T) {
			var status OrchestratorPipelineResult
			if err := json.Unmarshal([]byte(input), &status); err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(&status)
			if err != nil {
				t.Fatal(err)
			}
			var want, got map[string]interface{}
			if err := json.Unmarshal([]byte(input), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("status round trip = %s, want %s", data, input)
			}
			if message, ok := want["message"].(map[string]interface{}); ok {
				if status.Message == nil || !reflect.DeepEqual(status.Message.StringUnknownMap, message) {
					t.Fatalf("object message lost: %#v", status.Message)
				}
			}
		})
	}
}
