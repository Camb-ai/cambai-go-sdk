package dub

import (
	context "context"
	json "encoding/json"
	cambai "github.com/camb-ai/cambai-go-sdk"
	option "github.com/camb-ai/cambai-go-sdk/option"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func TestAgenticDubbingCreateAndPoll(t *testing.T) {
	created, polled := false, false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/dub":
			created = true
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body["mode"] != "agentic" || body["prompt"] != "Keep the tone formal." {
				t.Errorf("unexpected create body: %#v", body)
			}
			w.Write([]byte(`{"task_id":"agent_test"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/dub/agent_test":
			polled = true
			w.Write([]byte(`{"status":"ERROR","run_id":42,"message":{"side":"run","detail":"Render failed","agent":{"status":"completed"}}}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	c := NewClient(option.WithBaseURL(server.URL))
	createdTask, err := c.EndToEndDubbing(context.Background(), &cambai.EndToEndDubbingRequestPayload{
		VideoURL:        "https://example.com/video.mp4",
		SourceLanguage:  cambai.LanguagesEnUs,
		TargetLanguages: []cambai.Languages{cambai.LanguagesHiIn},
		Mode:            cambai.EndToEndDubbingRequestPayloadModeAgentic.Ptr(),
		Prompt:          cambai.String("Keep the tone formal."),
	})
	if err != nil {
		t.Fatal(err)
	}
	if createdTask == nil || createdTask.TaskID == nil || *createdTask.TaskID != "agent_test" {
		t.Fatalf("unexpected task: %#v", createdTask)
	}
	status, err := c.GetEndToEndDubbingStatus(context.Background(), *createdTask.TaskID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status == nil || status.Status != cambai.TaskStatusError || status.RunID == nil || *status.RunID != 42 {
		t.Fatalf("unexpected status: %#v", status)
	}
	if status.Message == nil || status.Message.StringUnknownMap["side"] != "run" || status.Message.StringUnknownMap["detail"] != "Render failed" {
		t.Fatalf("unexpected message: %#v", status.Message)
	}
	agent, ok := status.Message.StringUnknownMap["agent"].(map[string]interface{})
	if !ok || agent["status"] != "completed" {
		t.Fatalf("nested agent message lost: %#v", agent)
	}
	if !created || !polled {
		t.Fatalf("create called: %t, poll called: %t", created, polled)
	}
}
