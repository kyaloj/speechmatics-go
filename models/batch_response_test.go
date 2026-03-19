package models

import (
	"encoding/json"
	"testing"
)

// fullResponseJSON is a realistic Speechmatics batch API response containing
// all supported enrichment sections.
const fullResponseJSON = `{
  "format": "2.9",
  "job": {
    "id": "abc123",
    "created_at": "2024-01-15T10:30:00Z",
    "data_name": "meeting_recording.wav",
    "duration": 312.5,
    "status": "done"
  },
  "metadata": {
    "created_at": "2024-01-15T10:30:00Z",
    "type": "transcription",
    "transcription_config": {
      "language": "en"
    }
  },
  "results": [
    {
      "type": "word",
      "start_time": 0.5,
      "end_time": 0.9,
      "is_eos": false,
      "speaker": "S1",
      "channel": "channel_1",
      "alternatives": [
        {
          "confidence": 0.99,
          "content": "Hello",
          "language": "en",
          "speaker": "S1",
          "tags": ["greeting"]
        }
      ]
    },
    {
      "type": "punctuation",
      "start_time": 0.9,
      "end_time": 0.9,
      "attaches_to": "previous",
      "is_eos": true,
      "alternatives": [
        {
          "confidence": 1.0,
          "content": ".",
          "language": "en"
        }
      ]
    },
    {
      "type": "word",
      "start_time": 1.2,
      "end_time": 1.8,
      "speaker": "S2",
      "volume": 0.85,
      "alternatives": [
        {
          "confidence": 0.95,
          "content": "Welcome",
          "language": "en",
          "speaker": "S2"
        }
      ]
    }
  ],
  "sentiment_analysis": {
    "segments": [
      {
        "start_time": 0.5,
        "end_time": 0.9,
        "text": "Hello.",
        "sentiment": "positive",
        "confidence": 0.87,
        "speaker": "S1"
      },
      {
        "start_time": 1.2,
        "end_time": 1.8,
        "text": "Welcome",
        "sentiment": "neutral",
        "confidence": 0.65,
        "speaker": "S2"
      }
    ],
    "summary": {
      "overall": {
        "positive_count": 1,
        "neutral_count": 1,
        "negative_count": 0
      },
      "speakers": [
        {
          "speaker": "S1",
          "positive_count": 1,
          "neutral_count": 0,
          "negative_count": 0
        },
        {
          "speaker": "S2",
          "positive_count": 0,
          "neutral_count": 1,
          "negative_count": 0
        }
      ]
    }
  },
  "topics": {
    "segments": [
      {
        "text": "Hello. Welcome",
        "start_time": 0.5,
        "end_time": 1.8,
        "topics": [
          {"topic": "Greetings"},
          {"topic": "Introduction"}
        ]
      }
    ],
    "summary": {
      "Greetings": 1,
      "Introduction": 1
    }
  },
  "chapters": [
    {
      "title": "Opening Remarks",
      "summary": "The speakers greet each other.",
      "start_time": 0.0,
      "end_time": 5.0
    },
    {
      "title": "Main Discussion",
      "summary": "The speakers discuss the project timeline.",
      "start_time": 5.0,
      "end_time": 300.0
    }
  ],
  "summary": {
    "content": "A meeting recording where participants discuss project timelines and deliverables."
  },
  "translations": {
    "de": [
      {
        "content": "Hallo.",
        "start_time": 0.5,
        "end_time": 0.9,
        "speaker": "S1"
      },
      {
        "content": "Willkommen",
        "start_time": 1.2,
        "end_time": 1.8,
        "speaker": "S2"
      }
    ],
    "fr": [
      {
        "content": "Bonjour.",
        "start_time": 0.5,
        "end_time": 0.9,
        "speaker": "S1"
      }
    ]
  },
  "audio_events": [
    {
      "type": "music",
      "start_time": 300.0,
      "end_time": 310.0,
      "confidence": 0.92,
      "channel": "channel_1"
    },
    {
      "type": "laughter",
      "start_time": 150.0,
      "end_time": 152.5,
      "confidence": 0.78,
      "channel": "channel_1"
    }
  ],
  "audio_event_summary": {
    "music": {
      "count": 1,
      "total_duration": 10.0
    },
    "laughter": {
      "count": 1,
      "total_duration": 2.5
    }
  }
}`

func TestTranscriptResult_FullResponse(t *testing.T) {
	var result TranscriptResult
	if err := json.Unmarshal([]byte(fullResponseJSON), &result); err != nil {
		t.Fatalf("failed to unmarshal full response JSON: %v", err)
	}

	// Format
	if result.Format != "2.9" {
		t.Errorf("Format = %q, want %q", result.Format, "2.9")
	}

	// Job
	if result.Job.ID != "abc123" {
		t.Errorf("Job.ID = %q, want %q", result.Job.ID, "abc123")
	}
	if result.Job.CreatedAt != "2024-01-15T10:30:00Z" {
		t.Errorf("Job.CreatedAt = %q, want %q", result.Job.CreatedAt, "2024-01-15T10:30:00Z")
	}
	if result.Job.DataName != "meeting_recording.wav" {
		t.Errorf("Job.DataName = %q, want %q", result.Job.DataName, "meeting_recording.wav")
	}
	if result.Job.Duration != 312.5 {
		t.Errorf("Job.Duration = %f, want %f", result.Job.Duration, 312.5)
	}
	if result.Job.Status != "done" {
		t.Errorf("Job.Status = %q, want %q", result.Job.Status, "done")
	}

	// Metadata
	if result.Metadata == nil {
		t.Fatal("Metadata is nil, want non-nil")
	}
	if result.Metadata["type"] != "transcription" {
		t.Errorf("Metadata[type] = %v, want %q", result.Metadata["type"], "transcription")
	}

	// Results
	if len(result.Results) != 3 {
		t.Fatalf("len(Results) = %d, want 3", len(result.Results))
	}

	// First result: word
	r0 := result.Results[0]
	if r0.Type != "word" {
		t.Errorf("Results[0].Type = %q, want %q", r0.Type, "word")
	}
	if r0.StartTime != 0.5 {
		t.Errorf("Results[0].StartTime = %f, want %f", r0.StartTime, 0.5)
	}
	if r0.EndTime != 0.9 {
		t.Errorf("Results[0].EndTime = %f, want %f", r0.EndTime, 0.9)
	}
	if r0.Speaker != "S1" {
		t.Errorf("Results[0].Speaker = %q, want %q", r0.Speaker, "S1")
	}
	if r0.Channel != "channel_1" {
		t.Errorf("Results[0].Channel = %q, want %q", r0.Channel, "channel_1")
	}
	if r0.IsEOS {
		t.Errorf("Results[0].IsEOS = true, want false")
	}
	if len(r0.Alternatives) != 1 {
		t.Fatalf("len(Results[0].Alternatives) = %d, want 1", len(r0.Alternatives))
	}
	alt0 := r0.Alternatives[0]
	if alt0.Confidence != 0.99 {
		t.Errorf("Results[0].Alternatives[0].Confidence = %f, want %f", alt0.Confidence, 0.99)
	}
	if alt0.Content != "Hello" {
		t.Errorf("Results[0].Alternatives[0].Content = %q, want %q", alt0.Content, "Hello")
	}
	if alt0.Language != "en" {
		t.Errorf("Results[0].Alternatives[0].Language = %q, want %q", alt0.Language, "en")
	}
	if alt0.Speaker != "S1" {
		t.Errorf("Results[0].Alternatives[0].Speaker = %q, want %q", alt0.Speaker, "S1")
	}
	if len(alt0.Tags) != 1 || alt0.Tags[0] != "greeting" {
		t.Errorf("Results[0].Alternatives[0].Tags = %v, want [greeting]", alt0.Tags)
	}

	// Second result: punctuation
	r1 := result.Results[1]
	if r1.Type != "punctuation" {
		t.Errorf("Results[1].Type = %q, want %q", r1.Type, "punctuation")
	}
	if r1.AttachesTo != "previous" {
		t.Errorf("Results[1].AttachesTo = %q, want %q", r1.AttachesTo, "previous")
	}
	if !r1.IsEOS {
		t.Errorf("Results[1].IsEOS = false, want true")
	}

	// Third result: word with volume
	r2 := result.Results[2]
	if r2.Volume != 0.85 {
		t.Errorf("Results[2].Volume = %f, want %f", r2.Volume, 0.85)
	}
	if r2.Speaker != "S2" {
		t.Errorf("Results[2].Speaker = %q, want %q", r2.Speaker, "S2")
	}

	// Sentiment Analysis
	if result.SentimentAnalysis == nil {
		t.Fatal("SentimentAnalysis is nil, want non-nil")
	}
	if len(result.SentimentAnalysis.Segments) != 2 {
		t.Fatalf("len(SentimentAnalysis.Segments) = %d, want 2", len(result.SentimentAnalysis.Segments))
	}
	seg0 := result.SentimentAnalysis.Segments[0]
	if seg0.StartTime != 0.5 {
		t.Errorf("SentimentAnalysis.Segments[0].StartTime = %f, want %f", seg0.StartTime, 0.5)
	}
	if seg0.Text != "Hello." {
		t.Errorf("SentimentAnalysis.Segments[0].Text = %q, want %q", seg0.Text, "Hello.")
	}
	if seg0.Sentiment != "positive" {
		t.Errorf("SentimentAnalysis.Segments[0].Sentiment = %q, want %q", seg0.Sentiment, "positive")
	}
	if seg0.Confidence != 0.87 {
		t.Errorf("SentimentAnalysis.Segments[0].Confidence = %f, want %f", seg0.Confidence, 0.87)
	}
	if seg0.Speaker != "S1" {
		t.Errorf("SentimentAnalysis.Segments[0].Speaker = %q, want %q", seg0.Speaker, "S1")
	}

	// Sentiment Summary
	summary := result.SentimentAnalysis.Summary
	if summary.Overall.PositiveCount != 1 {
		t.Errorf("SentimentSummary.Overall.PositiveCount = %d, want 1", summary.Overall.PositiveCount)
	}
	if summary.Overall.NeutralCount != 1 {
		t.Errorf("SentimentSummary.Overall.NeutralCount = %d, want 1", summary.Overall.NeutralCount)
	}
	if summary.Overall.NegativeCount != 0 {
		t.Errorf("SentimentSummary.Overall.NegativeCount = %d, want 0", summary.Overall.NegativeCount)
	}
	if len(summary.Speakers) != 2 {
		t.Fatalf("len(SentimentSummary.Speakers) = %d, want 2", len(summary.Speakers))
	}
	if summary.Speakers[0].Speaker != "S1" {
		t.Errorf("SentimentSummary.Speakers[0].Speaker = %q, want %q", summary.Speakers[0].Speaker, "S1")
	}
	if summary.Speakers[0].PositiveCount != 1 {
		t.Errorf("SentimentSummary.Speakers[0].PositiveCount = %d, want 1", summary.Speakers[0].PositiveCount)
	}
	if summary.Speakers[1].Speaker != "S2" {
		t.Errorf("SentimentSummary.Speakers[1].Speaker = %q, want %q", summary.Speakers[1].Speaker, "S2")
	}
	if summary.Speakers[1].NeutralCount != 1 {
		t.Errorf("SentimentSummary.Speakers[1].NeutralCount = %d, want 1", summary.Speakers[1].NeutralCount)
	}

	// Topics
	if result.Topics == nil {
		t.Fatal("Topics is nil, want non-nil")
	}
	if len(result.Topics.Segments) != 1 {
		t.Fatalf("len(Topics.Segments) = %d, want 1", len(result.Topics.Segments))
	}
	topicSeg := result.Topics.Segments[0]
	if topicSeg.Text != "Hello. Welcome" {
		t.Errorf("Topics.Segments[0].Text = %q, want %q", topicSeg.Text, "Hello. Welcome")
	}
	if topicSeg.StartTime != 0.5 {
		t.Errorf("Topics.Segments[0].StartTime = %f, want %f", topicSeg.StartTime, 0.5)
	}
	if topicSeg.EndTime != 1.8 {
		t.Errorf("Topics.Segments[0].EndTime = %f, want %f", topicSeg.EndTime, 1.8)
	}
	if len(topicSeg.Topics) != 2 {
		t.Fatalf("len(Topics.Segments[0].Topics) = %d, want 2", len(topicSeg.Topics))
	}
	if topicSeg.Topics[0].Topic != "Greetings" {
		t.Errorf("Topics.Segments[0].Topics[0].Topic = %q, want %q", topicSeg.Topics[0].Topic, "Greetings")
	}
	if topicSeg.Topics[1].Topic != "Introduction" {
		t.Errorf("Topics.Segments[0].Topics[1].Topic = %q, want %q", topicSeg.Topics[1].Topic, "Introduction")
	}

	// Topics summary
	if result.Topics.Summary == nil {
		t.Fatal("Topics.Summary is nil, want non-nil")
	}
	if result.Topics.Summary["Greetings"] != 1 {
		t.Errorf("Topics.Summary[Greetings] = %d, want 1", result.Topics.Summary["Greetings"])
	}
	if result.Topics.Summary["Introduction"] != 1 {
		t.Errorf("Topics.Summary[Introduction] = %d, want 1", result.Topics.Summary["Introduction"])
	}

	// Chapters
	if len(result.Chapters) != 2 {
		t.Fatalf("len(Chapters) = %d, want 2", len(result.Chapters))
	}
	if result.Chapters[0].Title != "Opening Remarks" {
		t.Errorf("Chapters[0].Title = %q, want %q", result.Chapters[0].Title, "Opening Remarks")
	}
	if result.Chapters[0].Summary != "The speakers greet each other." {
		t.Errorf("Chapters[0].Summary = %q, want %q", result.Chapters[0].Summary, "The speakers greet each other.")
	}
	if result.Chapters[0].StartTime != 0.0 {
		t.Errorf("Chapters[0].StartTime = %f, want %f", result.Chapters[0].StartTime, 0.0)
	}
	if result.Chapters[0].EndTime != 5.0 {
		t.Errorf("Chapters[0].EndTime = %f, want %f", result.Chapters[0].EndTime, 5.0)
	}
	if result.Chapters[1].Title != "Main Discussion" {
		t.Errorf("Chapters[1].Title = %q, want %q", result.Chapters[1].Title, "Main Discussion")
	}

	// Summary
	if result.Summary == nil {
		t.Fatal("Summary is nil, want non-nil")
	}
	if result.Summary.Content != "A meeting recording where participants discuss project timelines and deliverables." {
		t.Errorf("Summary.Content = %q, want correct summary text", result.Summary.Content)
	}

	// Translations
	if result.Translations == nil {
		t.Fatal("Translations is nil, want non-nil")
	}
	if len(result.Translations) != 2 {
		t.Fatalf("len(Translations) = %d, want 2", len(result.Translations))
	}
	deTrans := result.Translations["de"]
	if len(deTrans) != 2 {
		t.Fatalf("len(Translations[de]) = %d, want 2", len(deTrans))
	}
	if deTrans[0].Content != "Hallo." {
		t.Errorf("Translations[de][0].Content = %q, want %q", deTrans[0].Content, "Hallo.")
	}
	if deTrans[0].Speaker != "S1" {
		t.Errorf("Translations[de][0].Speaker = %q, want %q", deTrans[0].Speaker, "S1")
	}
	if deTrans[1].Content != "Willkommen" {
		t.Errorf("Translations[de][1].Content = %q, want %q", deTrans[1].Content, "Willkommen")
	}
	frTrans := result.Translations["fr"]
	if len(frTrans) != 1 {
		t.Fatalf("len(Translations[fr]) = %d, want 1", len(frTrans))
	}
	if frTrans[0].Content != "Bonjour." {
		t.Errorf("Translations[fr][0].Content = %q, want %q", frTrans[0].Content, "Bonjour.")
	}

	// Audio Events
	if len(result.AudioEvents) != 2 {
		t.Fatalf("len(AudioEvents) = %d, want 2", len(result.AudioEvents))
	}
	if result.AudioEvents[0].Type != "music" {
		t.Errorf("AudioEvents[0].Type = %q, want %q", result.AudioEvents[0].Type, "music")
	}
	if result.AudioEvents[0].StartTime != 300.0 {
		t.Errorf("AudioEvents[0].StartTime = %f, want %f", result.AudioEvents[0].StartTime, 300.0)
	}
	if result.AudioEvents[0].EndTime != 310.0 {
		t.Errorf("AudioEvents[0].EndTime = %f, want %f", result.AudioEvents[0].EndTime, 310.0)
	}
	if result.AudioEvents[0].Confidence != 0.92 {
		t.Errorf("AudioEvents[0].Confidence = %f, want %f", result.AudioEvents[0].Confidence, 0.92)
	}
	if result.AudioEvents[0].Channel != "channel_1" {
		t.Errorf("AudioEvents[0].Channel = %q, want %q", result.AudioEvents[0].Channel, "channel_1")
	}
	if result.AudioEvents[1].Type != "laughter" {
		t.Errorf("AudioEvents[1].Type = %q, want %q", result.AudioEvents[1].Type, "laughter")
	}

	// Audio Event Summary
	if result.AudioEventSummary == nil {
		t.Fatal("AudioEventSummary is nil, want non-nil")
	}
	musicStats, ok := result.AudioEventSummary["music"]
	if !ok {
		t.Fatal("AudioEventSummary[music] not found")
	}
	if musicStats.Count != 1 {
		t.Errorf("AudioEventSummary[music].Count = %d, want 1", musicStats.Count)
	}
	if musicStats.TotalDuration != 10.0 {
		t.Errorf("AudioEventSummary[music].TotalDuration = %f, want %f", musicStats.TotalDuration, 10.0)
	}
	laughterStats, ok := result.AudioEventSummary["laughter"]
	if !ok {
		t.Fatal("AudioEventSummary[laughter] not found")
	}
	if laughterStats.Count != 1 {
		t.Errorf("AudioEventSummary[laughter].Count = %d, want 1", laughterStats.Count)
	}
	if laughterStats.TotalDuration != 2.5 {
		t.Errorf("AudioEventSummary[laughter].TotalDuration = %f, want %f", laughterStats.TotalDuration, 2.5)
	}
}

func TestTranscriptResult_MinimalResponse(t *testing.T) {
	minimalJSON := `{
		"format": "2.9",
		"job": {
			"id": "job-minimal",
			"status": "done"
		},
		"results": [
			{
				"type": "word",
				"start_time": 0.1,
				"end_time": 0.4,
				"alternatives": [
					{
						"confidence": 0.98,
						"content": "Test",
						"language": "en"
					}
				]
			}
		]
	}`

	var result TranscriptResult
	if err := json.Unmarshal([]byte(minimalJSON), &result); err != nil {
		t.Fatalf("failed to unmarshal minimal response JSON: %v", err)
	}

	if result.Format != "2.9" {
		t.Errorf("Format = %q, want %q", result.Format, "2.9")
	}
	if result.Job.ID != "job-minimal" {
		t.Errorf("Job.ID = %q, want %q", result.Job.ID, "job-minimal")
	}
	if result.Job.Status != "done" {
		t.Errorf("Job.Status = %q, want %q", result.Job.Status, "done")
	}

	// Optional fields should be nil/empty
	if result.SentimentAnalysis != nil {
		t.Errorf("SentimentAnalysis = %v, want nil", result.SentimentAnalysis)
	}
	if result.Topics != nil {
		t.Errorf("Topics = %v, want nil", result.Topics)
	}
	if result.Summary != nil {
		t.Errorf("Summary = %v, want nil", result.Summary)
	}
	if len(result.Chapters) != 0 {
		t.Errorf("len(Chapters) = %d, want 0", len(result.Chapters))
	}
	if len(result.Translations) != 0 {
		t.Errorf("len(Translations) = %d, want 0", len(result.Translations))
	}
	if len(result.AudioEvents) != 0 {
		t.Errorf("len(AudioEvents) = %d, want 0", len(result.AudioEvents))
	}
	if len(result.AudioEventSummary) != 0 {
		t.Errorf("len(AudioEventSummary) = %d, want 0", len(result.AudioEventSummary))
	}
	if len(result.Metadata) != 0 {
		t.Errorf("len(Metadata) = %d, want 0", len(result.Metadata))
	}

	// Verify the single result
	if len(result.Results) != 1 {
		t.Fatalf("len(Results) = %d, want 1", len(result.Results))
	}
	if result.Results[0].Alternatives[0].Content != "Test" {
		t.Errorf("Results[0].Alternatives[0].Content = %q, want %q", result.Results[0].Alternatives[0].Content, "Test")
	}
}

func TestSpeakerSentimentCounts_EmbeddingFlattensJSON(t *testing.T) {
	ssc := SpeakerSentimentCounts{
		Speaker: "S1",
		SentimentCounts: SentimentCounts{
			PositiveCount: 5,
			NeutralCount:  3,
			NegativeCount: 2,
		},
	}

	data, err := json.Marshal(ssc)
	if err != nil {
		t.Fatalf("failed to marshal SpeakerSentimentCounts: %v", err)
	}

	// Verify the JSON is flat (no nested "sentiment_counts" key)
	var flat map[string]interface{}
	if err := json.Unmarshal(data, &flat); err != nil {
		t.Fatalf("failed to unmarshal to map: %v", err)
	}

	// The speaker field should be at the top level
	if flat["speaker"] != "S1" {
		t.Errorf("flat[speaker] = %v, want %q", flat["speaker"], "S1")
	}

	// The sentiment count fields should be flattened at the top level
	if flat["positive_count"] != float64(5) {
		t.Errorf("flat[positive_count] = %v, want 5", flat["positive_count"])
	}
	if flat["neutral_count"] != float64(3) {
		t.Errorf("flat[neutral_count] = %v, want 3", flat["neutral_count"])
	}
	if flat["negative_count"] != float64(2) {
		t.Errorf("flat[negative_count] = %v, want 2", flat["negative_count"])
	}

	// There should be no nested "sentiment_counts" key
	if _, exists := flat["sentiment_counts"]; exists {
		t.Errorf("found nested 'sentiment_counts' key; embedding should flatten fields")
	}

	// Verify round-trip: unmarshal the JSON back into SpeakerSentimentCounts
	var roundTrip SpeakerSentimentCounts
	if err := json.Unmarshal(data, &roundTrip); err != nil {
		t.Fatalf("failed to round-trip unmarshal: %v", err)
	}
	if roundTrip.Speaker != "S1" {
		t.Errorf("roundTrip.Speaker = %q, want %q", roundTrip.Speaker, "S1")
	}
	if roundTrip.PositiveCount != 5 {
		t.Errorf("roundTrip.PositiveCount = %d, want 5", roundTrip.PositiveCount)
	}
	if roundTrip.NeutralCount != 3 {
		t.Errorf("roundTrip.NeutralCount = %d, want 3", roundTrip.NeutralCount)
	}
	if roundTrip.NegativeCount != 2 {
		t.Errorf("roundTrip.NegativeCount = %d, want 2", roundTrip.NegativeCount)
	}
}

func TestResultItem_EntityWithNestedForms(t *testing.T) {
	entityJSON := `{
		"type": "entity",
		"start_time": 10.5,
		"end_time": 12.0,
		"entity_class": "date",
		"alternatives": [
			{
				"confidence": 0.96,
				"content": "January 15th, 2024",
				"language": "en"
			}
		],
		"spoken_form": [
			{
				"type": "word",
				"start_time": 10.5,
				"end_time": 11.0,
				"alternatives": [
					{
						"confidence": 0.97,
						"content": "January",
						"language": "en"
					}
				]
			},
			{
				"type": "word",
				"start_time": 11.0,
				"end_time": 11.5,
				"alternatives": [
					{
						"confidence": 0.95,
						"content": "fifteenth",
						"language": "en"
					}
				]
			},
			{
				"type": "word",
				"start_time": 11.5,
				"end_time": 12.0,
				"alternatives": [
					{
						"confidence": 0.94,
						"content": "twenty twenty four",
						"language": "en"
					}
				]
			}
		],
		"written_form": [
			{
				"type": "word",
				"start_time": 10.5,
				"end_time": 12.0,
				"alternatives": [
					{
						"confidence": 0.96,
						"content": "01/15/2024",
						"language": "en"
					}
				]
			}
		]
	}`

	var item ResultItem
	if err := json.Unmarshal([]byte(entityJSON), &item); err != nil {
		t.Fatalf("failed to unmarshal entity ResultItem: %v", err)
	}

	if item.Type != "entity" {
		t.Errorf("Type = %q, want %q", item.Type, "entity")
	}
	if item.EntityClass != "date" {
		t.Errorf("EntityClass = %q, want %q", item.EntityClass, "date")
	}
	if item.StartTime != 10.5 {
		t.Errorf("StartTime = %f, want %f", item.StartTime, 10.5)
	}
	if item.EndTime != 12.0 {
		t.Errorf("EndTime = %f, want %f", item.EndTime, 12.0)
	}

	// Verify top-level alternatives
	if len(item.Alternatives) != 1 {
		t.Fatalf("len(Alternatives) = %d, want 1", len(item.Alternatives))
	}
	if item.Alternatives[0].Content != "January 15th, 2024" {
		t.Errorf("Alternatives[0].Content = %q, want %q", item.Alternatives[0].Content, "January 15th, 2024")
	}

	// Verify spoken form
	if len(item.SpokenForm) != 3 {
		t.Fatalf("len(SpokenForm) = %d, want 3", len(item.SpokenForm))
	}
	if item.SpokenForm[0].Alternatives[0].Content != "January" {
		t.Errorf("SpokenForm[0].Alternatives[0].Content = %q, want %q", item.SpokenForm[0].Alternatives[0].Content, "January")
	}
	if item.SpokenForm[1].Alternatives[0].Content != "fifteenth" {
		t.Errorf("SpokenForm[1].Alternatives[0].Content = %q, want %q", item.SpokenForm[1].Alternatives[0].Content, "fifteenth")
	}
	if item.SpokenForm[2].Alternatives[0].Content != "twenty twenty four" {
		t.Errorf("SpokenForm[2].Alternatives[0].Content = %q, want %q", item.SpokenForm[2].Alternatives[0].Content, "twenty twenty four")
	}

	// Verify written form
	if len(item.WrittenForm) != 1 {
		t.Fatalf("len(WrittenForm) = %d, want 1", len(item.WrittenForm))
	}
	if item.WrittenForm[0].Alternatives[0].Content != "01/15/2024" {
		t.Errorf("WrittenForm[0].Alternatives[0].Content = %q, want %q", item.WrittenForm[0].Alternatives[0].Content, "01/15/2024")
	}
}

func TestTranslations_MapDeserialization(t *testing.T) {
	translationsJSON := `{
		"format": "2.9",
		"job": {
			"id": "trans-job",
			"status": "done"
		},
		"translations": {
			"es": [
				{
					"content": "Hola mundo",
					"start_time": 0.0,
					"end_time": 1.5,
					"speaker": "S1"
				},
				{
					"content": "Buenos dias",
					"start_time": 2.0,
					"end_time": 3.5,
					"speaker": "S2"
				}
			],
			"ja": [
				{
					"content": "こんにちは世界",
					"start_time": 0.0,
					"end_time": 1.5,
					"speaker": "S1"
				}
			],
			"zh": []
		}
	}`

	var result TranscriptResult
	if err := json.Unmarshal([]byte(translationsJSON), &result); err != nil {
		t.Fatalf("failed to unmarshal translations JSON: %v", err)
	}

	if len(result.Translations) != 3 {
		t.Fatalf("len(Translations) = %d, want 3", len(result.Translations))
	}

	// Spanish translations
	es := result.Translations["es"]
	if len(es) != 2 {
		t.Fatalf("len(Translations[es]) = %d, want 2", len(es))
	}
	if es[0].Content != "Hola mundo" {
		t.Errorf("Translations[es][0].Content = %q, want %q", es[0].Content, "Hola mundo")
	}
	if es[0].StartTime != 0.0 {
		t.Errorf("Translations[es][0].StartTime = %f, want %f", es[0].StartTime, 0.0)
	}
	if es[0].EndTime != 1.5 {
		t.Errorf("Translations[es][0].EndTime = %f, want %f", es[0].EndTime, 1.5)
	}
	if es[0].Speaker != "S1" {
		t.Errorf("Translations[es][0].Speaker = %q, want %q", es[0].Speaker, "S1")
	}
	if es[1].Content != "Buenos dias" {
		t.Errorf("Translations[es][1].Content = %q, want %q", es[1].Content, "Buenos dias")
	}

	// Japanese translations
	ja := result.Translations["ja"]
	if len(ja) != 1 {
		t.Fatalf("len(Translations[ja]) = %d, want 1", len(ja))
	}
	if ja[0].Content != "こんにちは世界" {
		t.Errorf("Translations[ja][0].Content = %q, want %q", ja[0].Content, "こんにちは世界")
	}

	// Empty Chinese translations
	zh := result.Translations["zh"]
	if len(zh) != 0 {
		t.Errorf("len(Translations[zh]) = %d, want 0", len(zh))
	}
}

func TestAudioEventSummary_MapDeserialization(t *testing.T) {
	audioJSON := `{
		"format": "2.9",
		"job": {
			"id": "audio-events-job",
			"status": "done"
		},
		"audio_events": [
			{
				"type": "music",
				"start_time": 0.0,
				"end_time": 15.0,
				"confidence": 0.95,
				"channel": "channel_1"
			},
			{
				"type": "music",
				"start_time": 120.0,
				"end_time": 125.0,
				"confidence": 0.88,
				"channel": "channel_1"
			},
			{
				"type": "applause",
				"start_time": 300.0,
				"end_time": 308.0,
				"confidence": 0.91,
				"channel": "channel_1"
			}
		],
		"audio_event_summary": {
			"music": {
				"count": 2,
				"total_duration": 20.0
			},
			"applause": {
				"count": 1,
				"total_duration": 8.0
			}
		}
	}`

	var result TranscriptResult
	if err := json.Unmarshal([]byte(audioJSON), &result); err != nil {
		t.Fatalf("failed to unmarshal audio events JSON: %v", err)
	}

	// Audio Events
	if len(result.AudioEvents) != 3 {
		t.Fatalf("len(AudioEvents) = %d, want 3", len(result.AudioEvents))
	}
	if result.AudioEvents[0].Type != "music" {
		t.Errorf("AudioEvents[0].Type = %q, want %q", result.AudioEvents[0].Type, "music")
	}
	if result.AudioEvents[0].EndTime != 15.0 {
		t.Errorf("AudioEvents[0].EndTime = %f, want %f", result.AudioEvents[0].EndTime, 15.0)
	}
	if result.AudioEvents[0].Confidence != 0.95 {
		t.Errorf("AudioEvents[0].Confidence = %f, want %f", result.AudioEvents[0].Confidence, 0.95)
	}
	if result.AudioEvents[2].Type != "applause" {
		t.Errorf("AudioEvents[2].Type = %q, want %q", result.AudioEvents[2].Type, "applause")
	}

	// Audio Event Summary map
	if len(result.AudioEventSummary) != 2 {
		t.Fatalf("len(AudioEventSummary) = %d, want 2", len(result.AudioEventSummary))
	}

	music, ok := result.AudioEventSummary["music"]
	if !ok {
		t.Fatal("AudioEventSummary[music] not found")
	}
	if music.Count != 2 {
		t.Errorf("AudioEventSummary[music].Count = %d, want 2", music.Count)
	}
	if music.TotalDuration != 20.0 {
		t.Errorf("AudioEventSummary[music].TotalDuration = %f, want %f", music.TotalDuration, 20.0)
	}

	applause, ok := result.AudioEventSummary["applause"]
	if !ok {
		t.Fatal("AudioEventSummary[applause] not found")
	}
	if applause.Count != 1 {
		t.Errorf("AudioEventSummary[applause].Count = %d, want 1", applause.Count)
	}
	if applause.TotalDuration != 8.0 {
		t.Errorf("AudioEventSummary[applause].TotalDuration = %f, want %f", applause.TotalDuration, 8.0)
	}
}

func TestTranscriptResult_MarshalRoundTrip(t *testing.T) {
	// Build a TranscriptResult programmatically and verify it survives marshal/unmarshal
	original := TranscriptResult{
		Format: "2.9",
		Job: JobInfo{
			ID:        "roundtrip-job",
			CreatedAt: "2024-06-01T00:00:00Z",
			DataName:  "test.wav",
			Duration:  60.0,
			Status:    "done",
		},
		Results: []ResultItem{
			{
				Type:      "word",
				StartTime: 0.0,
				EndTime:   0.5,
				Speaker:   "S1",
				Alternatives: []Alternative{
					{Confidence: 0.99, Content: "Round", Language: "en"},
				},
			},
		},
		SentimentAnalysis: &SentimentAnalysis{
			Segments: []SentimentSegment{
				{StartTime: 0.0, EndTime: 0.5, Text: "Round", Sentiment: "neutral", Confidence: 0.8, Speaker: "S1"},
			},
			Summary: SentimentSummary{
				Overall: SentimentCounts{PositiveCount: 0, NeutralCount: 1, NegativeCount: 0},
			},
		},
		Summary: &Summary{Content: "A round trip test."},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal TranscriptResult: %v", err)
	}

	var decoded TranscriptResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal round-trip JSON: %v", err)
	}

	if decoded.Format != original.Format {
		t.Errorf("Format = %q, want %q", decoded.Format, original.Format)
	}
	if decoded.Job.ID != original.Job.ID {
		t.Errorf("Job.ID = %q, want %q", decoded.Job.ID, original.Job.ID)
	}
	if decoded.Job.Duration != original.Job.Duration {
		t.Errorf("Job.Duration = %f, want %f", decoded.Job.Duration, original.Job.Duration)
	}
	if len(decoded.Results) != 1 {
		t.Fatalf("len(Results) = %d, want 1", len(decoded.Results))
	}
	if decoded.Results[0].Alternatives[0].Content != "Round" {
		t.Errorf("Results[0].Alternatives[0].Content = %q, want %q", decoded.Results[0].Alternatives[0].Content, "Round")
	}
	if decoded.SentimentAnalysis == nil {
		t.Fatal("SentimentAnalysis is nil after round trip")
	}
	if decoded.SentimentAnalysis.Summary.Overall.NeutralCount != 1 {
		t.Errorf("SentimentAnalysis.Summary.Overall.NeutralCount = %d, want 1", decoded.SentimentAnalysis.Summary.Overall.NeutralCount)
	}
	if decoded.Summary == nil || decoded.Summary.Content != "A round trip test." {
		t.Errorf("Summary.Content = %v, want %q", decoded.Summary, "A round trip test.")
	}
}

// --- Topics.Summary flexible parsing tests ---

func TestTopics_UnmarshalJSON_OldIntFormat(t *testing.T) {
	input := `{"segments":[],"summary":{"Greetings":1,"Introduction":2}}`
	var topics Topics
	if err := json.Unmarshal([]byte(input), &topics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if topics.Summary["Greetings"] != 1 {
		t.Errorf("Greetings = %d, want 1", topics.Summary["Greetings"])
	}
	if topics.Summary["Introduction"] != 2 {
		t.Errorf("Introduction = %d, want 2", topics.Summary["Introduction"])
	}
}

func TestTopics_UnmarshalJSON_NewObjectWithCount(t *testing.T) {
	input := `{"segments":[],"summary":{"Greetings":{"count":3},"Support":{"count":5}}}`
	var topics Topics
	if err := json.Unmarshal([]byte(input), &topics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if topics.Summary["Greetings"] != 3 {
		t.Errorf("Greetings = %d, want 3", topics.Summary["Greetings"])
	}
	if topics.Summary["Support"] != 5 {
		t.Errorf("Support = %d, want 5", topics.Summary["Support"])
	}
}

func TestTopics_UnmarshalJSON_NewObjectWithoutCount(t *testing.T) {
	input := `{"segments":[],"summary":{"Greetings":{"confidence":0.9}}}`
	var topics Topics
	if err := json.Unmarshal([]byte(input), &topics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if topics.Summary["Greetings"] != 1 {
		t.Errorf("Greetings = %d, want 1 (default)", topics.Summary["Greetings"])
	}
}

func TestTopics_UnmarshalJSON_EmptySummary(t *testing.T) {
	input := `{"segments":[],"summary":{}}`
	var topics Topics
	if err := json.Unmarshal([]byte(input), &topics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(topics.Summary) != 0 {
		t.Errorf("len(Summary) = %d, want 0", len(topics.Summary))
	}
}

func TestTopics_UnmarshalJSON_NullSummary(t *testing.T) {
	input := `{"segments":[]}`
	var topics Topics
	if err := json.Unmarshal([]byte(input), &topics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(topics.Summary) != 0 {
		t.Errorf("len(Summary) = %d, want 0", len(topics.Summary))
	}
}

func TestTopics_UnmarshalJSON_MixedFormats(t *testing.T) {
	input := `{"segments":[],"summary":{"A":2,"B":{"count":5},"C":{"other":"data"}}}`
	var topics Topics
	if err := json.Unmarshal([]byte(input), &topics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if topics.Summary["A"] != 2 {
		t.Errorf("A = %d, want 2", topics.Summary["A"])
	}
	if topics.Summary["B"] != 5 {
		t.Errorf("B = %d, want 5", topics.Summary["B"])
	}
	if topics.Summary["C"] != 1 {
		t.Errorf("C = %d, want 1 (default)", topics.Summary["C"])
	}
}
