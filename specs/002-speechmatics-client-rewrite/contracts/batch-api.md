# Batch REST API Contract

**Version**: Speechmatics API v2
**Base URL**: `https://asr.api.speechmatics.com/v2`
**Management API Base URL**: `https://mp.speechmatics.com`

All endpoints require authentication via the `Authorization: Bearer <api_key_or_jwt>` header unless otherwise noted.

---

## Table of Contents

1. [Submit Batch Job](#1-submit-batch-job)
2. [List Jobs](#2-list-jobs)
3. [Get Job Status](#3-get-job-status)
4. [Get Transcript](#4-get-transcript)
5. [Delete Job](#5-delete-job)
6. [Get Usage](#6-get-usage)
7. [Generate Temporary JWT Key](#7-generate-temporary-jwt-key)
8. [Feature Discovery](#8-feature-discovery)
9. [Common Error Responses](#9-common-error-responses)

---

## 1. Submit Batch Job

Submit an audio file (or remote URL) for asynchronous transcription.

- **Method**: `POST`
- **Path**: `/v2/jobs`
- **Content-Type**: `multipart/form-data`
- **Success Status**: `201 Created`

### Request

The request body is `multipart/form-data` with two parts:

| Part Name   | Type   | Required | Description                                      |
|-------------|--------|----------|--------------------------------------------------|
| `data_file` | binary | No*      | The audio file to transcribe                     |
| `config`    | JSON   | Yes      | Job configuration as a JSON string               |

*`data_file` is required unless `fetch_data` is provided in the config.

### Headers

```
Authorization: Bearer <api_key_or_jwt>
Content-Type: multipart/form-data; boundary=<boundary>
```

### Config JSON Schema

```json
{
  "type": "transcription",
  "transcription_config": {
    "language": "en",
    "operating_point": "enhanced",
    "diarization": "speaker",
    "enable_entities": true,
    "additional_vocab": [
      {
        "content": "Speechmatics",
        "sounds_like": ["speech matics", "speech mattics"]
      }
    ],
    "punctuation_overrides": {
      "permitted_marks": [".", ",", "?", "!"]
    },
    "speaker_diarization_config": {
      "max_speakers": 5
    },
    "channel_diarization_labels": ["caller", "agent"],
    "domain": "finance",
    "output_locale": "en-US"
  },
  "sentiment_analysis_config": {},
  "summarization_config": {
    "content_type": "auto",
    "summary_length": "brief",
    "summary_type": "paragraphs"
  },
  "auto_chapters_config": {},
  "topic_detection_config": {
    "topics": [
      { "topic": "billing" },
      { "topic": "technical support" }
    ]
  },
  "translation_config": {
    "target_languages": ["es", "fr"],
    "enable_partials": false
  },
  "audio_events_config": {
    "types": ["laughter", "music", "applause"]
  },
  "audio_filtering_config": {
    "remove_ranges": []
  },
  "transcript_filtering_config": {
    "remove_disfluencies": true,
    "replacements": []
  },
  "language_identification_config": {
    "expected_languages": ["en", "es"]
  },
  "fetch_data": {
    "url": "https://example.com/audio.mp3"
  },
  "notification_config": [
    {
      "url": "https://example.com/webhook",
      "contents": ["transcript", "transcript.json-v2"],
      "method": "post",
      "auth_headers": ["Authorization: Bearer webhook-token"]
    }
  ],
  "tracking": {
    "title": "My Job",
    "reference": "ref-12345",
    "tags": ["production", "batch-1"]
  }
}
```

### Response

**Status 201 Created**

```json
{
  "id": "en0z7qlvxw"
}
```

### Error Responses

| Status | Code              | Description                                       |
|--------|-------------------|---------------------------------------------------|
| 400    | Bad Request       | Invalid config JSON, unsupported language, or missing required fields |
| 401    | Unauthorized      | Missing or invalid API key / JWT                  |
| 403    | Forbidden         | API key lacks permission for this operation       |
| 429    | Too Many Requests | Rate limit exceeded or concurrent job limit reached |

**Error response body**:

```json
{
  "code": 400,
  "error": "Bad Request",
  "message": "language is required in transcription_config"
}
```

---

## 2. List Jobs

Retrieve a list of batch transcription jobs.

- **Method**: `GET`
- **Path**: `/v2/jobs`
- **Success Status**: `200 OK`

### Headers

```
Authorization: Bearer <api_key_or_jwt>
```

### Query Parameters

| Parameter    | Type    | Required | Description                         |
|--------------|---------|----------|-------------------------------------|
| `limit`      | integer | No       | Maximum number of jobs to return    |
| `created_before` | string | No   | ISO 8601 timestamp filter           |

### Response

**Status 200 OK**

```json
{
  "jobs": [
    {
      "id": "en0z7qlvxw",
      "status": "done",
      "created_at": "2024-01-15T10:30:00.000Z",
      "data_name": "audio.mp3",
      "duration": 125,
      "config": {
        "type": "transcription",
        "transcription_config": {
          "language": "en",
          "diarization": "speaker",
          "operating_point": "enhanced"
        }
      }
    },
    {
      "id": "xk8m2pqrst",
      "status": "running",
      "created_at": "2024-01-15T11:00:00.000Z",
      "data_name": "meeting.wav",
      "duration": 0,
      "config": {
        "type": "transcription",
        "transcription_config": {
          "language": "en"
        }
      }
    }
  ]
}
```

### Error Responses

| Status | Code         | Description                                 |
|--------|--------------|---------------------------------------------|
| 401    | Unauthorized | Missing or invalid API key / JWT            |
| 403    | Forbidden    | API key lacks permission for this operation |

---

## 3. Get Job Status

Retrieve the details and status of a specific batch job.

- **Method**: `GET`
- **Path**: `/v2/jobs/{id}`
- **Success Status**: `200 OK`

### Path Parameters

| Parameter | Type   | Required | Description      |
|-----------|--------|----------|------------------|
| `id`      | string | Yes      | The job ID       |

### Headers

```
Authorization: Bearer <api_key_or_jwt>
```

### Response

**Status 200 OK**

```json
{
  "job": {
    "id": "en0z7qlvxw",
    "status": "done",
    "created_at": "2024-01-15T10:30:00.000Z",
    "data_name": "audio.mp3",
    "duration": 125,
    "config": {
      "type": "transcription",
      "transcription_config": {
        "language": "en",
        "diarization": "speaker",
        "operating_point": "enhanced",
        "enable_entities": true
      },
      "sentiment_analysis_config": {},
      "summarization_config": {
        "content_type": "auto",
        "summary_length": "brief",
        "summary_type": "paragraphs"
      }
    },
    "tracking": {
      "title": "My Job",
      "reference": "ref-12345",
      "tags": ["production"]
    },
    "errors": null
  }
}
```

### Job Status Values

| Status      | Description                                       |
|-------------|---------------------------------------------------|
| `running`   | Job is currently being processed                  |
| `done`      | Job completed successfully                        |
| `rejected`  | Job was rejected (invalid audio, config, etc.)    |
| `deleted`   | Job was deleted                                   |
| `expired`   | Job results have expired and been cleaned up      |

### Error Responses

| Status | Code         | Description                                 |
|--------|--------------|---------------------------------------------|
| 401    | Unauthorized | Missing or invalid API key / JWT            |
| 403    | Forbidden    | API key lacks permission for this operation |
| 404    | Not Found    | Job ID does not exist                       |

---

## 4. Get Transcript

Retrieve the transcription results for a completed job.

- **Method**: `GET`
- **Path**: `/v2/jobs/{id}/transcript`
- **Success Status**: `200 OK`

### Path Parameters

| Parameter | Type   | Required | Description      |
|-----------|--------|----------|------------------|
| `id`      | string | Yes      | The job ID       |

### Query Parameters

| Parameter | Type   | Required | Default   | Description                           |
|-----------|--------|----------|-----------|---------------------------------------|
| `format`  | string | No       | `json-v2` | Output format: `json-v2`, `txt`, `srt` |

### Headers

```
Authorization: Bearer <api_key_or_jwt>
```

### Response: `format=json-v2`

**Status 200 OK**
**Content-Type**: `application/json`

```json
{
  "format": "2.9",
  "job": {
    "id": "en0z7qlvxw",
    "created_at": "2024-01-15T10:30:00.000Z",
    "data_name": "audio.mp3",
    "duration": 125,
    "status": "done"
  },
  "metadata": {
    "created_at": "2024-01-15T10:32:00.000Z",
    "type": "transcription",
    "transcription_config": {
      "language": "en",
      "operating_point": "enhanced",
      "diarization": "speaker"
    }
  },
  "results": [
    {
      "type": "word",
      "start_time": 0.15,
      "end_time": 0.45,
      "alternatives": [
        {
          "content": "Hello",
          "confidence": 0.99,
          "language": "en",
          "speaker": "S1"
        }
      ]
    },
    {
      "type": "punctuation",
      "alternatives": [
        {
          "content": ",",
          "confidence": 1.0
        }
      ],
      "attaches_to": "previous"
    },
    {
      "type": "entity",
      "start_time": 1.2,
      "end_time": 1.8,
      "entity_class": "date",
      "alternatives": [
        {
          "content": "January 15th",
          "confidence": 0.95,
          "language": "en",
          "speaker": "S1"
        }
      ],
      "spoken_form": [
        {
          "type": "word",
          "start_time": 1.2,
          "end_time": 1.5,
          "alternatives": [{ "content": "January", "confidence": 0.95 }]
        },
        {
          "type": "word",
          "start_time": 1.5,
          "end_time": 1.8,
          "alternatives": [{ "content": "fifteenth", "confidence": 0.95 }]
        }
      ],
      "written_form": [
        {
          "type": "word",
          "alternatives": [{ "content": "January 15th", "confidence": 0.95 }]
        }
      ]
    }
  ],
  "sentiment_analysis": {
    "segments": [
      {
        "start_time": 0.0,
        "end_time": 5.0,
        "text": "Hello, I'm very happy with the service.",
        "sentiment": "positive",
        "speaker": "S1",
        "confidence": 0.92
      },
      {
        "start_time": 5.0,
        "end_time": 10.0,
        "text": "The billing issue was frustrating.",
        "sentiment": "negative",
        "speaker": "S2",
        "confidence": 0.87
      }
    ],
    "summary": {
      "overall": {
        "positive_count": 3,
        "neutral_count": 2,
        "negative_count": 1
      },
      "speakers": [
        {
          "speaker": "S1",
          "positive_count": 2,
          "neutral_count": 1,
          "negative_count": 0
        },
        {
          "speaker": "S2",
          "positive_count": 1,
          "neutral_count": 1,
          "negative_count": 1
        }
      ]
    }
  },
  "topics": {
    "segments": [
      {
        "start_time": 0.0,
        "end_time": 30.0,
        "topics": [
          { "topic": "customer service", "confidence": 0.85 },
          { "topic": "billing", "confidence": 0.72 }
        ]
      }
    ],
    "summary": {
      "overall": {
        "topics": [
          { "topic": "customer service", "count": 5, "confidence": 0.88 },
          { "topic": "billing", "count": 3, "confidence": 0.75 }
        ]
      }
    }
  },
  "chapters": [
    {
      "start_time": 0.0,
      "end_time": 60.0,
      "title": "Introduction and greeting",
      "summary": "The agent greets the customer and asks how they can help."
    },
    {
      "start_time": 60.0,
      "end_time": 125.0,
      "title": "Billing inquiry resolution",
      "summary": "The customer describes a billing discrepancy and the agent resolves it."
    }
  ],
  "summary": {
    "content": "A customer called regarding a billing discrepancy on their recent invoice. The agent identified the issue as a duplicate charge and processed a refund."
  },
  "translations": {
    "es": {
      "results": [
        {
          "type": "word",
          "start_time": 0.15,
          "end_time": 0.45,
          "alternatives": [
            { "content": "Hola", "confidence": 0.95, "language": "es" }
          ]
        }
      ]
    }
  },
  "audio_events": [
    {
      "type": "laughter",
      "start_time": 45.0,
      "end_time": 47.5,
      "confidence": 0.82
    }
  ],
  "audio_event_summary": {
    "overall": {
      "laughter": { "count": 2, "total_duration": 5.0 },
      "music": { "count": 0, "total_duration": 0.0 }
    }
  }
}
```

### Response: `format=txt`

**Status 200 OK**
**Content-Type**: `text/plain`

```
Hello, I'm very happy with the service. The billing issue was frustrating.
```

### Response: `format=srt`

**Status 200 OK**
**Content-Type**: `text/plain`

```
1
00:00:00,150 --> 00:00:05,000
Hello, I'm very happy with the service.

2
00:00:05,000 --> 00:00:10,000
The billing issue was frustrating.
```

### Error Responses

| Status | Code         | Description                                     |
|--------|--------------|------------------------------------------------ |
| 401    | Unauthorized | Missing or invalid API key / JWT                |
| 403    | Forbidden    | API key lacks permission for this operation     |
| 404    | Not Found    | Job ID does not exist or results not yet ready  |
| 429    | Too Many Requests | Rate limit exceeded                        |

---

## 5. Delete Job

Delete a batch transcription job.

- **Method**: `DELETE`
- **Path**: `/v2/jobs/{id}`
- **Success Status**: `200 OK`

### Path Parameters

| Parameter | Type   | Required | Description      |
|-----------|--------|----------|------------------|
| `id`      | string | Yes      | The job ID       |

### Query Parameters

| Parameter | Type    | Required | Default | Description                                |
|-----------|---------|----------|---------|--------------------------------------------|
| `force`   | boolean | No       | `false` | Force delete even if job is still running  |

### Headers

```
Authorization: Bearer <api_key_or_jwt>
```

### Response

**Status 200 OK**

```json
{
  "job": {
    "id": "en0z7qlvxw",
    "status": "deleted"
  }
}
```

### Error Responses

| Status | Code         | Description                                 |
|--------|--------------|---------------------------------------------|
| 401    | Unauthorized | Missing or invalid API key / JWT            |
| 403    | Forbidden    | API key lacks permission for this operation |
| 404    | Not Found    | Job ID does not exist                       |
| 429    | Too Many Requests | Rate limit exceeded                    |

---

## 6. Get Usage

Retrieve API usage statistics.

- **Method**: `GET`
- **Path**: `/v2/usage`
- **Success Status**: `200 OK`

### Headers

```
Authorization: Bearer <api_key_or_jwt>
```

### Query Parameters

| Parameter | Type   | Required | Description                       |
|-----------|--------|----------|-----------------------------------|
| `since`   | string | No       | ISO 8601 start date               |
| `until`   | string | No       | ISO 8601 end date                 |

### Response

**Status 200 OK**

```json
{
  "usage": {
    "since": "2024-01-01T00:00:00.000Z",
    "until": "2024-01-31T23:59:59.000Z",
    "summary": {
      "total_count": 150,
      "total_duration_hours": 42.5,
      "total_cost_hours": 42.5
    },
    "details": [
      {
        "type": "transcription",
        "operating_point": "enhanced",
        "language": "en",
        "count": 100,
        "duration_hours": 30.0
      },
      {
        "type": "transcription",
        "operating_point": "standard",
        "language": "es",
        "count": 50,
        "duration_hours": 12.5
      }
    ]
  }
}
```

### Error Responses

| Status | Code         | Description                                 |
|--------|--------------|---------------------------------------------|
| 401    | Unauthorized | Missing or invalid API key / JWT            |
| 403    | Forbidden    | API key lacks permission for this operation |

---

## 7. Generate Temporary JWT Key

Generate a short-lived JWT token from a long-lived API key. This endpoint is on the management platform, not the ASR API.

- **Method**: `POST`
- **Base URL**: `https://mp.speechmatics.com`
- **Path**: `/v1/api_keys`
- **Content-Type**: `application/json`
- **Success Status**: `200 OK`

### Query Parameters

| Parameter | Type   | Required | Description                                  |
|-----------|--------|----------|----------------------------------------------|
| `type`    | string | Yes      | Token type: `batch` or `rt` (real-time)      |

### Headers

```
Authorization: Bearer <long_lived_api_key>
Content-Type: application/json
```

### Request Body

```json
{
  "ttl": 3600
}
```

| Field | Type    | Required | Description                                |
|-------|---------|----------|--------------------------------------------|
| `ttl` | integer | Yes      | Time-to-live in seconds (max 86400 / 24h)  |

### Response

**Status 200 OK**

```json
{
  "key_value": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_at": "2024-01-15T11:30:00.000Z"
}
```

### Error Responses

| Status | Code         | Description                                      |
|--------|--------------|--------------------------------------------------|
| 400    | Bad Request  | Invalid TTL value or missing type parameter      |
| 401    | Unauthorized | Missing or invalid long-lived API key            |
| 403    | Forbidden    | API key lacks permission for key generation      |
| 429    | Too Many Requests | Rate limit exceeded                         |

---

## 8. Feature Discovery

Discover supported languages, features, and translation pairs.

- **Method**: `GET`
- **Path**: `/v1/discovery/features`
- **Success Status**: `200 OK`

### Headers

```
Authorization: Bearer <api_key_or_jwt>
```

### Response

**Status 200 OK**

```json
{
  "batch": {
    "languages": [
      {
        "language": "en",
        "name": "English",
        "operating_points": ["standard", "enhanced"],
        "features": {
          "diarization": ["none", "speaker", "channel"],
          "sentiment_analysis": true,
          "summarization": true,
          "auto_chapters": true,
          "topic_detection": true,
          "translation": true,
          "audio_events": true,
          "entities": true
        }
      },
      {
        "language": "es",
        "name": "Spanish",
        "operating_points": ["standard", "enhanced"],
        "features": {
          "diarization": ["none", "speaker"],
          "sentiment_analysis": true,
          "summarization": false,
          "auto_chapters": false,
          "topic_detection": true,
          "translation": true,
          "audio_events": true,
          "entities": true
        }
      }
    ],
    "translation_pairs": [
      { "source": "en", "targets": ["es", "fr", "de", "it", "pt"] },
      { "source": "es", "targets": ["en"] }
    ]
  },
  "realtime": {
    "languages": [
      {
        "language": "en",
        "name": "English",
        "operating_points": ["standard", "enhanced"],
        "features": {
          "diarization": ["none", "speaker"],
          "translation": true,
          "audio_events": true,
          "entities": true
        }
      }
    ],
    "translation_pairs": [
      { "source": "en", "targets": ["es", "fr", "de"] }
    ]
  }
}
```

### Error Responses

| Status | Code         | Description                                 |
|--------|--------------|---------------------------------------------|
| 401    | Unauthorized | Missing or invalid API key / JWT            |

---

## 9. Common Error Responses

All API endpoints may return the following error responses. Error bodies follow a consistent format.

### Error Body Format

```json
{
  "code": 401,
  "error": "Unauthorized",
  "message": "Authentication token is missing or invalid"
}
```

### Standard Error Codes

| Status | Error               | Description                                                |
|--------|---------------------|------------------------------------------------------------|
| 400    | Bad Request         | Malformed request body, invalid parameters, or unsupported config values |
| 401    | Unauthorized        | Missing `Authorization` header or invalid/expired token    |
| 403    | Forbidden           | Authenticated but lacking permission for the requested operation |
| 404    | Not Found           | The requested resource (job, transcript) does not exist    |
| 429    | Too Many Requests   | Rate limit or concurrent job limit exceeded; retry after backoff |

### Rate Limiting

When a `429` response is received, the response may include:

```
Retry-After: 30
```

The `Retry-After` header indicates the number of seconds to wait before retrying the request. The client should surface this information to the caller but does not automatically retry.

### Regional Base URLs

| Region        | Batch URL                                  | Management URL                    |
|---------------|-------------------------------------------|-----------------------------------|
| US (default)  | `https://asr.api.speechmatics.com/v2`     | `https://mp.speechmatics.com`     |
| EU            | `https://eu2.asr.api.speechmatics.com/v2` | `https://mp.speechmatics.com`     |
| AU            | `https://au.asr.api.speechmatics.com/v2`  | `https://mp.speechmatics.com`     |

The management platform URL (`mp.speechmatics.com`) is shared across all regions. Only the ASR API URL varies by region.
