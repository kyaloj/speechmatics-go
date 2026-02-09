package models

import (
	"encoding/json"
	"testing"
)

func TestStartRecognitionMessageSerialization(t *testing.T) {
	msg := StartRecognitionMessage{
		Message: "StartRecognition",
		AudioFormat: AudioFormat{
			Type:       "raw",
			Encoding:   "pcm_f32le",
			SampleRate: 16000,
		},
		TranscriptionConfig: RTTranscriptionConfig{
			Language:       "en",
			OperatingPoint: "enhanced",
			EnablePartials: true,
			MaxDelay:       2.0,
			MaxDelayMode:   "flexible",
		},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal StartRecognitionMessage: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal to map: %v", err)
	}

	// Check message type
	if raw["message"] != "StartRecognition" {
		t.Errorf("expected message %q, got %q", "StartRecognition", raw["message"])
	}

	// Check audio_format is present and has correct fields
	af, ok := raw["audio_format"].(map[string]interface{})
	if !ok {
		t.Fatal("audio_format is missing or not an object")
	}
	if af["type"] != "raw" {
		t.Errorf("expected audio_format.type %q, got %q", "raw", af["type"])
	}
	if af["encoding"] != "pcm_f32le" {
		t.Errorf("expected audio_format.encoding %q, got %q", "pcm_f32le", af["encoding"])
	}
	if af["sample_rate"] != float64(16000) {
		t.Errorf("expected audio_format.sample_rate %v, got %v", 16000, af["sample_rate"])
	}

	// Check transcription_config is present and has correct fields
	tc, ok := raw["transcription_config"].(map[string]interface{})
	if !ok {
		t.Fatal("transcription_config is missing or not an object")
	}
	if tc["language"] != "en" {
		t.Errorf("expected transcription_config.language %q, got %q", "en", tc["language"])
	}
	if tc["operating_point"] != "enhanced" {
		t.Errorf("expected transcription_config.operating_point %q, got %q", "enhanced", tc["operating_point"])
	}
	if tc["enable_partials"] != true {
		t.Errorf("expected transcription_config.enable_partials true, got %v", tc["enable_partials"])
	}
	if tc["max_delay"] != float64(2.0) {
		t.Errorf("expected transcription_config.max_delay %v, got %v", 2.0, tc["max_delay"])
	}
	if tc["max_delay_mode"] != "flexible" {
		t.Errorf("expected transcription_config.max_delay_mode %q, got %q", "flexible", tc["max_delay_mode"])
	}
}

func TestRTTranscriptionConfigFieldsSerializeAtSameLevel(t *testing.T) {
	cfg := RTTranscriptionConfig{
		Language:       "en",
		OperatingPoint: "enhanced",
		Diarization:    "speaker",
		EnablePartials: true,
		MaxDelay:       3.5,
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("failed to marshal RTTranscriptionConfig: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal to map: %v", err)
	}

	// All fields should be at the top level, NOT nested under a "transcription_config" key
	if _, exists := raw["transcription_config"]; exists {
		t.Error("RTTranscriptionConfig should not contain a nested transcription_config key")
	}

	// Verify all expected fields are at the top level
	expectedFields := map[string]interface{}{
		"language":        "en",
		"operating_point": "enhanced",
		"diarization":     "speaker",
		"enable_partials": true,
		"max_delay":       3.5,
	}

	for field, expected := range expectedFields {
		val, exists := raw[field]
		if !exists {
			t.Errorf("expected field %q at top level, but it was missing", field)
			continue
		}
		if val != expected {
			t.Errorf("expected %q = %v, got %v", field, expected, val)
		}
	}
}

func TestRTTranscriptionConfigWithConversationConfig(t *testing.T) {
	cfg := RTTranscriptionConfig{
		Language: "en",
		ConversationConfig: &ConversationConfig{
			EndOfUtteranceSilenceTrigger: 1.5,
		},
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	cc, ok := raw["conversation_config"].(map[string]interface{})
	if !ok {
		t.Fatal("conversation_config should be present")
	}
	if cc["end_of_utterance_silence_trigger"] != 1.5 {
		t.Errorf("expected end_of_utterance_silence_trigger 1.5, got %v", cc["end_of_utterance_silence_trigger"])
	}
}

func TestEndOfStreamMessageSerialization(t *testing.T) {
	msg := EndOfStreamMessage{
		Message:   "EndOfStream",
		LastSeqNo: 42,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal EndOfStreamMessage: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal to map: %v", err)
	}

	if raw["message"] != "EndOfStream" {
		t.Errorf("expected message %q, got %q", "EndOfStream", raw["message"])
	}
	if raw["last_seq_no"] != float64(42) {
		t.Errorf("expected last_seq_no %v, got %v", 42, raw["last_seq_no"])
	}
}

func TestEndOfStreamMessageRoundTrip(t *testing.T) {
	original := EndOfStreamMessage{
		Message:   "EndOfStream",
		LastSeqNo: 99,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded EndOfStreamMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Message != original.Message {
		t.Errorf("expected Message %q, got %q", original.Message, decoded.Message)
	}
	if decoded.LastSeqNo != original.LastSeqNo {
		t.Errorf("expected LastSeqNo %d, got %d", original.LastSeqNo, decoded.LastSeqNo)
	}
}

func TestForceEndOfUtteranceMessageSerialization(t *testing.T) {
	msg := ForceEndOfUtteranceMessage{
		Message: "ForceEndOfUtterance",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal ForceEndOfUtteranceMessage: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal to map: %v", err)
	}

	if raw["message"] != "ForceEndOfUtterance" {
		t.Errorf("expected message %q, got %q", "ForceEndOfUtterance", raw["message"])
	}

	// Channel should be omitted when empty
	if _, exists := raw["channel"]; exists {
		t.Error("channel should be omitted when empty")
	}
}

func TestForceEndOfUtteranceMessageWithChannel(t *testing.T) {
	msg := ForceEndOfUtteranceMessage{
		Message: "ForceEndOfUtterance",
		Channel: "left",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if raw["channel"] != "left" {
		t.Errorf("expected channel %q, got %q", "left", raw["channel"])
	}
}

func TestSetRecognitionConfigMessageSerialization(t *testing.T) {
	msg := SetRecognitionConfigMessage{
		Message: "SetRecognitionConfig",
		TranscriptionConfig: RTTranscriptionConfig{
			Language:       "en",
			MaxDelay:       5.0,
			EnablePartials: true,
		},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal SetRecognitionConfigMessage: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal to map: %v", err)
	}

	if raw["message"] != "SetRecognitionConfig" {
		t.Errorf("expected message %q, got %q", "SetRecognitionConfig", raw["message"])
	}

	tc, ok := raw["transcription_config"].(map[string]interface{})
	if !ok {
		t.Fatal("transcription_config is missing or not an object")
	}
	if tc["language"] != "en" {
		t.Errorf("expected language %q, got %q", "en", tc["language"])
	}
	if tc["max_delay"] != float64(5.0) {
		t.Errorf("expected max_delay %v, got %v", 5.0, tc["max_delay"])
	}
	if tc["enable_partials"] != true {
		t.Errorf("expected enable_partials true, got %v", tc["enable_partials"])
	}
}

func TestRecognitionStartedMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "RecognitionStarted",
		"id": "abc123-session-id",
		"language_pack_info": {
			"language_description": "English",
			"word_delimiter": " ",
			"writing_direction": "left-to-right"
		}
	}`

	var msg RecognitionStartedMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal RecognitionStartedMessage: %v", err)
	}

	if msg.Message != "RecognitionStarted" {
		t.Errorf("expected Message %q, got %q", "RecognitionStarted", msg.Message)
	}
	if msg.ID != "abc123-session-id" {
		t.Errorf("expected ID %q, got %q", "abc123-session-id", msg.ID)
	}
	if msg.LanguagePackInfo.LanguageDescription != "English" {
		t.Errorf("expected LanguageDescription %q, got %q", "English", msg.LanguagePackInfo.LanguageDescription)
	}
	if msg.LanguagePackInfo.WordDelimiter != " " {
		t.Errorf("expected WordDelimiter %q, got %q", " ", msg.LanguagePackInfo.WordDelimiter)
	}
	if msg.LanguagePackInfo.WritingDirection != "left-to-right" {
		t.Errorf("expected WritingDirection %q, got %q", "left-to-right", msg.LanguagePackInfo.WritingDirection)
	}
}

func TestAddTranscriptMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "AddTranscript",
		"format": "2.9",
		"metadata": {
			"start_time": 1.23,
			"end_time": 4.56
		},
		"transcript": "Hello world.",
		"results": [
			{
				"type": "word",
				"start_time": 1.23,
				"end_time": 2.00,
				"alternatives": [
					{
						"content": "Hello",
						"confidence": 0.99,
						"language": "en",
						"speaker": "S1"
					}
				],
				"speaker": "S1"
			},
			{
				"type": "word",
				"start_time": 2.10,
				"end_time": 3.50,
				"alternatives": [
					{
						"content": "world",
						"confidence": 0.97,
						"language": "en",
						"speaker": "S1"
					}
				],
				"speaker": "S1"
			},
			{
				"type": "punctuation",
				"start_time": 3.50,
				"end_time": 3.50,
				"alternatives": [
					{
						"content": ".",
						"confidence": 1.0
					}
				],
				"attaches_to": "previous",
				"is_eos": true
			}
		]
	}`

	var msg TranscriptMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal TranscriptMessage: %v", err)
	}

	if msg.Message != "AddTranscript" {
		t.Errorf("expected Message %q, got %q", "AddTranscript", msg.Message)
	}
	if msg.Format != "2.9" {
		t.Errorf("expected Format %q, got %q", "2.9", msg.Format)
	}
	if msg.Metadata.StartTime != 1.23 {
		t.Errorf("expected StartTime %v, got %v", 1.23, msg.Metadata.StartTime)
	}
	if msg.Metadata.EndTime != 4.56 {
		t.Errorf("expected EndTime %v, got %v", 4.56, msg.Metadata.EndTime)
	}
	if msg.Transcript != "Hello world." {
		t.Errorf("expected Transcript %q, got %q", "Hello world.", msg.Transcript)
	}
	if len(msg.Results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(msg.Results))
	}

	// Verify first word result
	word := msg.Results[0]
	if word.Type != "word" {
		t.Errorf("expected first result type %q, got %q", "word", word.Type)
	}
	if word.StartTime != 1.23 {
		t.Errorf("expected first result start_time %v, got %v", 1.23, word.StartTime)
	}
	if len(word.Alternatives) != 1 {
		t.Fatalf("expected 1 alternative, got %d", len(word.Alternatives))
	}
	if word.Alternatives[0].Content != "Hello" {
		t.Errorf("expected alternative content %q, got %q", "Hello", word.Alternatives[0].Content)
	}
	if word.Alternatives[0].Confidence != 0.99 {
		t.Errorf("expected alternative confidence %v, got %v", 0.99, word.Alternatives[0].Confidence)
	}
	if word.Speaker != "S1" {
		t.Errorf("expected speaker %q, got %q", "S1", word.Speaker)
	}

	// Verify punctuation result
	punct := msg.Results[2]
	if punct.Type != "punctuation" {
		t.Errorf("expected third result type %q, got %q", "punctuation", punct.Type)
	}
	if punct.AttachesTo != "previous" {
		t.Errorf("expected attaches_to %q, got %q", "previous", punct.AttachesTo)
	}
	if !punct.IsEOS {
		t.Error("expected is_eos to be true")
	}
}

func TestAddPartialTranscriptMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "AddPartialTranscript",
		"format": "2.9",
		"metadata": {
			"start_time": 5.00,
			"end_time": 7.30
		},
		"transcript": "this is a partial",
		"results": [
			{
				"type": "word",
				"start_time": 5.00,
				"end_time": 5.50,
				"alternatives": [
					{
						"content": "this",
						"confidence": 0.85
					}
				]
			},
			{
				"type": "word",
				"start_time": 5.60,
				"end_time": 5.80,
				"alternatives": [
					{
						"content": "is",
						"confidence": 0.90
					}
				]
			},
			{
				"type": "word",
				"start_time": 5.90,
				"end_time": 6.00,
				"alternatives": [
					{
						"content": "a",
						"confidence": 0.92
					}
				]
			},
			{
				"type": "word",
				"start_time": 6.10,
				"end_time": 7.30,
				"alternatives": [
					{
						"content": "partial",
						"confidence": 0.78
					}
				]
			}
		]
	}`

	var msg TranscriptMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal partial TranscriptMessage: %v", err)
	}

	if msg.Message != "AddPartialTranscript" {
		t.Errorf("expected Message %q, got %q", "AddPartialTranscript", msg.Message)
	}
	if msg.Transcript != "this is a partial" {
		t.Errorf("expected Transcript %q, got %q", "this is a partial", msg.Transcript)
	}
	if len(msg.Results) != 4 {
		t.Fatalf("expected 4 results, got %d", len(msg.Results))
	}
	if msg.Results[3].Alternatives[0].Content != "partial" {
		t.Errorf("expected last word %q, got %q", "partial", msg.Results[3].Alternatives[0].Content)
	}
	if msg.Results[3].Alternatives[0].Confidence != 0.78 {
		t.Errorf("expected last word confidence %v, got %v", 0.78, msg.Results[3].Alternatives[0].Confidence)
	}
}

func TestTranslationMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "AddTranslation",
		"format": "2.9",
		"language": "de",
		"results": [
			{
				"content": "Hallo Welt.",
				"start_time": 1.23,
				"end_time": 4.56,
				"speaker": "S1"
			}
		]
	}`

	var msg TranslationMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal TranslationMessage: %v", err)
	}

	if msg.Message != "AddTranslation" {
		t.Errorf("expected Message %q, got %q", "AddTranslation", msg.Message)
	}
	if msg.Format != "2.9" {
		t.Errorf("expected Format %q, got %q", "2.9", msg.Format)
	}
	if msg.Language != "de" {
		t.Errorf("expected Language %q, got %q", "de", msg.Language)
	}
	if len(msg.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(msg.Results))
	}
	if msg.Results[0].Content != "Hallo Welt." {
		t.Errorf("expected Content %q, got %q", "Hallo Welt.", msg.Results[0].Content)
	}
	if msg.Results[0].StartTime != 1.23 {
		t.Errorf("expected StartTime %v, got %v", 1.23, msg.Results[0].StartTime)
	}
	if msg.Results[0].EndTime != 4.56 {
		t.Errorf("expected EndTime %v, got %v", 4.56, msg.Results[0].EndTime)
	}
	if msg.Results[0].Speaker != "S1" {
		t.Errorf("expected Speaker %q, got %q", "S1", msg.Results[0].Speaker)
	}
}

func TestAudioEventMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "AddAudioEvent",
		"event": {
			"type": "laughter",
			"start_time": 10.5,
			"end_time": 12.3,
			"confidence": 0.92,
			"channel": "left"
		}
	}`

	var msg AudioEventMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal AudioEventMessage: %v", err)
	}

	if msg.Message != "AddAudioEvent" {
		t.Errorf("expected Message %q, got %q", "AddAudioEvent", msg.Message)
	}
	if msg.Event.Type != "laughter" {
		t.Errorf("expected Event.Type %q, got %q", "laughter", msg.Event.Type)
	}
	if msg.Event.StartTime != 10.5 {
		t.Errorf("expected Event.StartTime %v, got %v", 10.5, msg.Event.StartTime)
	}
	if msg.Event.EndTime != 12.3 {
		t.Errorf("expected Event.EndTime %v, got %v", 12.3, msg.Event.EndTime)
	}
	if msg.Event.Confidence != 0.92 {
		t.Errorf("expected Event.Confidence %v, got %v", 0.92, msg.Event.Confidence)
	}
	if msg.Event.Channel != "left" {
		t.Errorf("expected Event.Channel %q, got %q", "left", msg.Event.Channel)
	}
}

func TestInfoMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "Info",
		"type": "recognition_quality",
		"quality": "good",
		"reason": "Audio quality is acceptable",
		"code": 3001,
		"seq_no": 15
	}`

	var msg InfoMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal InfoMessage: %v", err)
	}

	if msg.Message != "Info" {
		t.Errorf("expected Message %q, got %q", "Info", msg.Message)
	}
	if msg.Type != "recognition_quality" {
		t.Errorf("expected Type %q, got %q", "recognition_quality", msg.Type)
	}
	if msg.Quality != "good" {
		t.Errorf("expected Quality %q, got %q", "good", msg.Quality)
	}
	if msg.Reason != "Audio quality is acceptable" {
		t.Errorf("expected Reason %q, got %q", "Audio quality is acceptable", msg.Reason)
	}
	if msg.Code != 3001 {
		t.Errorf("expected Code %d, got %d", 3001, msg.Code)
	}
	if msg.SeqNo != 15 {
		t.Errorf("expected SeqNo %d, got %d", 15, msg.SeqNo)
	}
}

func TestInfoMessageUsageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "Info",
		"type": "usage",
		"reason": "Current usage statistics",
		"usage": 3600,
		"quota": 10000
	}`

	var msg InfoMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal InfoMessage: %v", err)
	}

	if msg.Type != "usage" {
		t.Errorf("expected Type %q, got %q", "usage", msg.Type)
	}
	if msg.Usage != 3600 {
		t.Errorf("expected Usage %d, got %d", 3600, msg.Usage)
	}
	if msg.Quota != 10000 {
		t.Errorf("expected Quota %d, got %d", 10000, msg.Quota)
	}
}

func TestWarningMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "Warning",
		"type": "duration_limit_exceeded",
		"reason": "Session approaching maximum allowed duration",
		"code": 4001,
		"duration_limit": 3600.0
	}`

	var msg WarningMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal WarningMessage: %v", err)
	}

	if msg.Message != "Warning" {
		t.Errorf("expected Message %q, got %q", "Warning", msg.Message)
	}
	if msg.Type != "duration_limit_exceeded" {
		t.Errorf("expected Type %q, got %q", "duration_limit_exceeded", msg.Type)
	}
	if msg.Reason != "Session approaching maximum allowed duration" {
		t.Errorf("expected Reason %q, got %q", "Session approaching maximum allowed duration", msg.Reason)
	}
	if msg.Code != 4001 {
		t.Errorf("expected Code %d, got %d", 4001, msg.Code)
	}
	if msg.DurationLimit != 3600.0 {
		t.Errorf("expected DurationLimit %v, got %v", 3600.0, msg.DurationLimit)
	}
}

func TestErrorMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "Error",
		"type": "invalid_message",
		"reason": "Received message with unknown type",
		"code": 4003
	}`

	var msg ErrorMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal ErrorMessage: %v", err)
	}

	if msg.Message != "Error" {
		t.Errorf("expected Message %q, got %q", "Error", msg.Message)
	}
	if msg.Type != "invalid_message" {
		t.Errorf("expected Type %q, got %q", "invalid_message", msg.Type)
	}
	if msg.Reason != "Received message with unknown type" {
		t.Errorf("expected Reason %q, got %q", "Received message with unknown type", msg.Reason)
	}
	if msg.Code != 4003 {
		t.Errorf("expected Code %d, got %d", 4003, msg.Code)
	}
}

func TestErrorMessageNotAuthorisedDeserialization(t *testing.T) {
	jsonData := `{
		"message": "Error",
		"type": "not_authorised",
		"reason": "API key is invalid or expired"
	}`

	var msg ErrorMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal ErrorMessage: %v", err)
	}

	if msg.Type != "not_authorised" {
		t.Errorf("expected Type %q, got %q", "not_authorised", msg.Type)
	}
	if msg.Reason != "API key is invalid or expired" {
		t.Errorf("expected Reason %q, got %q", "API key is invalid or expired", msg.Reason)
	}
	if msg.Code != 0 {
		t.Errorf("expected Code %d when omitted, got %d", 0, msg.Code)
	}
}

func TestEndOfTranscriptMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "EndOfTranscript"
	}`

	var msg EndOfTranscriptMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal EndOfTranscriptMessage: %v", err)
	}

	if msg.Message != "EndOfTranscript" {
		t.Errorf("expected Message %q, got %q", "EndOfTranscript", msg.Message)
	}
}

func TestEndOfUtteranceMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "EndOfUtterance",
		"metadata": {
			"start_time": 0.0,
			"end_time": 5.67
		},
		"channel": "right"
	}`

	var msg EndOfUtteranceMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal EndOfUtteranceMessage: %v", err)
	}

	if msg.Message != "EndOfUtterance" {
		t.Errorf("expected Message %q, got %q", "EndOfUtterance", msg.Message)
	}
	if msg.Metadata.StartTime != 0.0 {
		t.Errorf("expected StartTime %v, got %v", 0.0, msg.Metadata.StartTime)
	}
	if msg.Metadata.EndTime != 5.67 {
		t.Errorf("expected EndTime %v, got %v", 5.67, msg.Metadata.EndTime)
	}
	if msg.Channel != "right" {
		t.Errorf("expected Channel %q, got %q", "right", msg.Channel)
	}
}

func TestAudioAddedMessageDeserialization(t *testing.T) {
	jsonData := `{
		"message": "AudioAdded",
		"seq_no": 7
	}`

	var msg AudioAddedMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal AudioAddedMessage: %v", err)
	}

	if msg.Message != "AudioAdded" {
		t.Errorf("expected Message %q, got %q", "AudioAdded", msg.Message)
	}
	if msg.SeqNo != 7 {
		t.Errorf("expected SeqNo %d, got %d", 7, msg.SeqNo)
	}
}

func TestTranscriptMessageWithChannelDeserialization(t *testing.T) {
	jsonData := `{
		"message": "AddTranscript",
		"format": "2.9",
		"metadata": {
			"start_time": 0.0,
			"end_time": 2.0
		},
		"transcript": "Yes",
		"results": [
			{
				"type": "word",
				"start_time": 0.0,
				"end_time": 0.5,
				"channel": "left",
				"alternatives": [
					{
						"content": "Yes",
						"confidence": 0.95
					}
				]
			}
		],
		"channel": "left"
	}`

	var msg TranscriptMessage
	if err := json.Unmarshal([]byte(jsonData), &msg); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if msg.Channel != "left" {
		t.Errorf("expected Channel %q, got %q", "left", msg.Channel)
	}
	if msg.Results[0].Channel != "left" {
		t.Errorf("expected result Channel %q, got %q", "left", msg.Results[0].Channel)
	}
}

func TestStartRecognitionMessageWithAllAudioFormats(t *testing.T) {
	tests := []struct {
		name   string
		format AudioFormat
	}{
		{
			name: "raw_pcm_f32le",
			format: AudioFormat{
				Type:       "raw",
				Encoding:   "pcm_f32le",
				SampleRate: 16000,
			},
		},
		{
			name: "raw_pcm_s16le",
			format: AudioFormat{
				Type:       "raw",
				Encoding:   "pcm_s16le",
				SampleRate: 44100,
			},
		},
		{
			name: "file",
			format: AudioFormat{
				Type: "file",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := StartRecognitionMessage{
				Message:     "StartRecognition",
				AudioFormat: tc.format,
				TranscriptionConfig: RTTranscriptionConfig{
					Language: "en",
				},
			}

			data, err := json.Marshal(msg)
			if err != nil {
				t.Fatalf("failed to marshal: %v", err)
			}

			var decoded StartRecognitionMessage
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("failed to unmarshal: %v", err)
			}

			if decoded.AudioFormat.Type != tc.format.Type {
				t.Errorf("expected Type %q, got %q", tc.format.Type, decoded.AudioFormat.Type)
			}
			if decoded.AudioFormat.Encoding != tc.format.Encoding {
				t.Errorf("expected Encoding %q, got %q", tc.format.Encoding, decoded.AudioFormat.Encoding)
			}
			if decoded.AudioFormat.SampleRate != tc.format.SampleRate {
				t.Errorf("expected SampleRate %d, got %d", tc.format.SampleRate, decoded.AudioFormat.SampleRate)
			}
		})
	}
}

func TestAudioFormatOmitsEmptyFields(t *testing.T) {
	af := AudioFormat{
		Type: "file",
	}

	data, err := json.Marshal(af)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if _, exists := raw["encoding"]; exists {
		t.Error("encoding should be omitted when empty")
	}
	if _, exists := raw["sample_rate"]; exists {
		t.Error("sample_rate should be omitted when zero")
	}
}

func TestRTTranscriptionConfigOmitsEmptyFields(t *testing.T) {
	cfg := RTTranscriptionConfig{
		Language: "en",
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	// Language should always be present
	if raw["language"] != "en" {
		t.Errorf("expected language %q, got %q", "en", raw["language"])
	}

	// All optional fields should be omitted
	omittedFields := []string{
		"operating_point", "diarization", "domain", "output_locale",
		"additional_vocab", "enable_entities", "punctuation_overrides",
		"speaker_diarization_config", "channel_diarization_labels",
		"enable_partials", "max_delay", "max_delay_mode",
		"conversation_config", "audio_filtering_config",
		"transcript_filtering_config", "translation_config",
		"audio_events_config",
	}
	for _, field := range omittedFields {
		if _, exists := raw[field]; exists {
			t.Errorf("field %q should be omitted when empty/zero", field)
		}
	}
}

func TestTranscriptMetadataRoundTrip(t *testing.T) {
	original := TranscriptMetadata{
		StartTime: 12.345,
		EndTime:   67.890,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded TranscriptMetadata
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.StartTime != original.StartTime {
		t.Errorf("expected StartTime %v, got %v", original.StartTime, decoded.StartTime)
	}
	if decoded.EndTime != original.EndTime {
		t.Errorf("expected EndTime %v, got %v", original.EndTime, decoded.EndTime)
	}
}

func TestLanguagePackInfoRoundTrip(t *testing.T) {
	original := LanguagePackInfo{
		LanguageDescription: "Japanese",
		WordDelimiter:       "",
		WritingDirection:    "left-to-right",
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded LanguagePackInfo
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.LanguageDescription != original.LanguageDescription {
		t.Errorf("expected LanguageDescription %q, got %q", original.LanguageDescription, decoded.LanguageDescription)
	}
	if decoded.WritingDirection != original.WritingDirection {
		t.Errorf("expected WritingDirection %q, got %q", original.WritingDirection, decoded.WritingDirection)
	}
}

func TestStartRecognitionMessageFullConfigSerialization(t *testing.T) {
	msg := StartRecognitionMessage{
		Message: "StartRecognition",
		AudioFormat: AudioFormat{
			Type:       "raw",
			Encoding:   "pcm_s16le",
			SampleRate: 44100,
		},
		TranscriptionConfig: RTTranscriptionConfig{
			Language:       "en",
			OperatingPoint: "enhanced",
			Diarization:    "speaker",
			OutputLocale:   "en-US",
			EnableEntities: true,
			EnablePartials: true,
			MaxDelay:       2.0,
			MaxDelayMode:   "flexible",
			ConversationConfig: &ConversationConfig{
				EndOfUtteranceSilenceTrigger: 1.0,
			},
		},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	// Verify round-trip
	var decoded StartRecognitionMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Message != "StartRecognition" {
		t.Errorf("expected Message %q, got %q", "StartRecognition", decoded.Message)
	}
	if decoded.AudioFormat.SampleRate != 44100 {
		t.Errorf("expected SampleRate %d, got %d", 44100, decoded.AudioFormat.SampleRate)
	}
	if decoded.TranscriptionConfig.Diarization != "speaker" {
		t.Errorf("expected Diarization %q, got %q", "speaker", decoded.TranscriptionConfig.Diarization)
	}
	if decoded.TranscriptionConfig.EnableEntities != true {
		t.Error("expected EnableEntities true")
	}
	if decoded.TranscriptionConfig.ConversationConfig == nil {
		t.Fatal("expected ConversationConfig to be non-nil")
	}
	if decoded.TranscriptionConfig.ConversationConfig.EndOfUtteranceSilenceTrigger != 1.0 {
		t.Errorf("expected EndOfUtteranceSilenceTrigger %v, got %v",
			1.0, decoded.TranscriptionConfig.ConversationConfig.EndOfUtteranceSilenceTrigger)
	}
}
