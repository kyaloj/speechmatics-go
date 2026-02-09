# Real-Time WebSocket API Contract

**Version**: Speechmatics API v2
**Protocol**: WebSocket (WSS)
**Base URL**: `wss://{region}.rt.speechmatics.com/v2`

---

## Table of Contents

1. [Connection](#1-connection)
2. [Client-to-Server Messages](#2-client-to-server-messages)
   - [StartRecognition](#21-startrecognition)
   - [AddAudio](#22-addaudio)
   - [EndOfStream](#23-endofstream)
   - [ForceEndOfUtterance](#24-forceendofutterance)
   - [SetRecognitionConfig](#25-setrecognitionconfig)
3. [Server-to-Client Messages](#3-server-to-client-messages)
   - [RecognitionStarted](#31-recognitionstarted)
   - [AudioAdded](#32-audioadded)
   - [AddTranscript](#33-addtranscript)
   - [AddPartialTranscript](#34-addpartialtranscript)
   - [AddTranslation](#35-addtranslation)
   - [AddPartialTranslation](#36-addpartialtranslation)
   - [EndOfUtterance](#37-endofutterance)
   - [EndOfTranscript](#38-endoftranscript)
   - [AudioEventStarted](#39-audioeventstarted)
   - [AudioEventEnded](#310-audioeventended)
   - [Info](#311-info)
   - [Warning](#312-warning)
   - [Error](#313-error)
4. [WebSocket Close Codes](#4-websocket-close-codes)
5. [Session Lifecycle](#5-session-lifecycle)
6. [Session Limits](#6-session-limits)

---

## 1. Connection

### Endpoint

```
wss://{region}.rt.speechmatics.com/v2
```

### Regional URLs

| Region        | WebSocket URL                                 |
|---------------|-----------------------------------------------|
| US (default)  | `wss://eu2.rt.speechmatics.com/v2`            |
| EU            | `wss://eu2.rt.speechmatics.com/v2`            |
| AU            | `wss://au.rt.speechmatics.com/v2`             |

### Authentication

Authentication is provided via one of two methods:

**Method A: Authorization Header** (preferred)

```
Authorization: Bearer <api_key_or_jwt>
```

Sent as part of the WebSocket upgrade request headers.

**Method B: Query Parameter**

```
wss://eu2.rt.speechmatics.com/v2?jwt=<jwt_token>
```

The `jwt` query parameter is used when the WebSocket client library does not support custom headers (e.g., browser-based clients). For server-side Go clients, the header method is preferred.

### Connection Handshake

1. Client opens a WebSocket connection to the endpoint with authentication.
2. The server accepts the connection (HTTP 101 Upgrade).
3. Client sends `StartRecognition` as the first message.
4. Server responds with `RecognitionStarted`.
5. Client begins sending audio data.

### Connection Failure

If authentication fails, the server rejects the WebSocket upgrade with an HTTP error:

| HTTP Status | Description                              |
|-------------|------------------------------------------|
| 401         | Missing or invalid authentication        |
| 403         | Authenticated but lacking RT permission  |
| 429         | Too many concurrent sessions             |

---

## 2. Client-to-Server Messages

All client-to-server messages are JSON text frames except `AddAudio`, which is a binary frame.

### 2.1 StartRecognition

**Direction**: Client -> Server
**Frame Type**: Text (JSON)
**When Sent**: Immediately after WebSocket connection is established. Must be the first message sent by the client.

This message configures the transcription session including audio format, language, and all feature options.

```json
{
  "message": "StartRecognition",
  "audio_format": {
    "type": "raw",
    "encoding": "pcm_s16le",
    "sample_rate": 16000
  },
  "transcription_config": {
    "language": "en",
    "operating_point": "enhanced",
    "enable_partials": true,
    "enable_entities": true,
    "max_delay": 2.0,
    "max_delay_mode": "flexible",
    "diarization": "speaker",
    "speaker_diarization_config": {
      "max_speakers": 5
    },
    "additional_vocab": [
      {
        "content": "Speechmatics",
        "sounds_like": ["speech matics"]
      }
    ],
    "punctuation_overrides": {
      "permitted_marks": [".", ",", "?", "!"]
    },
    "output_locale": "en-US"
  },
  "translation_config": {
    "target_languages": ["es", "fr"],
    "enable_partials": true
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
  }
}
```

#### `audio_format` Object

| Field         | Type    | Required | Description                                              |
|---------------|---------|----------|----------------------------------------------------------|
| `type`        | string  | Yes      | `"raw"` for PCM audio, `"file"` for file-based formats  |
| `encoding`    | string  | Yes*     | Audio encoding: `"pcm_s16le"`, `"pcm_f32le"`, `"mulaw"` |
| `sample_rate` | integer | Yes*     | Sample rate in Hz (e.g., 8000, 16000, 44100)             |

*`encoding` and `sample_rate` are required when `type` is `"raw"`. When `type` is `"file"`, the format is auto-detected from the audio data.

#### `transcription_config` Object

| Field                        | Type    | Required | Description                                                |
|------------------------------|---------|----------|------------------------------------------------------------|
| `language`                   | string  | Yes      | Language code (e.g., `"en"`, `"es"`, `"fr"`)               |
| `operating_point`            | string  | No       | `"standard"` or `"enhanced"` (default: `"enhanced"`)       |
| `enable_partials`            | boolean | No       | Send partial transcripts as audio is processed             |
| `enable_entities`            | boolean | No       | Enable named entity recognition                            |
| `max_delay`                  | float   | No       | Maximum delay in seconds before finalizing output (default: 2.0) |
| `max_delay_mode`             | string  | No       | `"flexible"` or `"fixed"`                                  |
| `diarization`                | string  | No       | `"none"` or `"speaker"` (default: `"none"`)                |
| `speaker_diarization_config` | object  | No       | Speaker diarization settings (e.g., `max_speakers`)        |
| `additional_vocab`           | array   | No       | Custom vocabulary items with optional `sounds_like`        |
| `punctuation_overrides`      | object  | No       | Override default punctuation behavior                      |
| `output_locale`              | string  | No       | Locale for output formatting (e.g., `"en-US"`)            |
| `channel_diarization_labels` | array   | No       | Labels for channel-based diarization                       |
| `conversation_config`        | object  | No       | Conversation-specific settings                             |

#### `translation_config` Object

| Field              | Type    | Required | Description                                  |
|--------------------|---------|----------|----------------------------------------------|
| `target_languages` | array   | Yes      | List of target language codes (e.g., `["es"]`) |
| `enable_partials`  | boolean | No       | Send partial translations                    |

#### `audio_events_config` Object

| Field   | Type  | Required | Description                                       |
|---------|-------|----------|---------------------------------------------------|
| `types` | array | No       | Event types to detect: `"laughter"`, `"music"`, `"applause"` |

---

### 2.2 AddAudio

**Direction**: Client -> Server
**Frame Type**: Binary
**When Sent**: Continuously after `RecognitionStarted` is received. Audio data is sent as raw binary frames.

The audio data must match the `audio_format` specified in `StartRecognition`.

- For `type: "raw"`: Send raw PCM samples as binary data.
- For `type: "file"`: Send file chunks as binary data.

There is no JSON wrapper. Each binary WebSocket frame contains only audio bytes.

The client must track a sequence number for each binary frame sent. This sequence number is used in the `EndOfStream` message to indicate the last audio frame.

**Binary frame**: `<raw audio bytes>`

---

### 2.3 EndOfStream

**Direction**: Client -> Server
**Frame Type**: Text (JSON)
**When Sent**: After all audio data has been sent. Signals that no more audio will follow. The client must then wait for `EndOfTranscript` before closing the connection.

```json
{
  "message": "EndOfStream",
  "last_seq_no": 42
}
```

| Field         | Type    | Required | Description                                        |
|---------------|---------|----------|----------------------------------------------------|
| `message`     | string  | Yes      | Must be `"EndOfStream"`                            |
| `last_seq_no` | integer | Yes      | Sequence number of the last `AddAudio` binary frame sent |

---

### 2.4 ForceEndOfUtterance

**Direction**: Client -> Server
**Frame Type**: Text (JSON)
**When Sent**: When the client wants to force the server to finalize the current utterance and produce a final transcript, even if the server has not detected a natural endpoint. Useful for push-to-talk interfaces.

```json
{
  "message": "ForceEndOfUtterance"
}
```

| Field     | Type   | Required | Description                       |
|-----------|--------|----------|-----------------------------------|
| `message` | string | Yes      | Must be `"ForceEndOfUtterance"`   |

---

### 2.5 SetRecognitionConfig

**Direction**: Client -> Server
**Frame Type**: Text (JSON)
**When Sent**: Mid-session to update recognition configuration. Not all fields can be changed mid-session. Only the fields listed below are allowed to be updated.

```json
{
  "message": "SetRecognitionConfig",
  "transcription_config": {
    "max_delay": 5.0,
    "max_delay_mode": "fixed",
    "additional_vocab": [
      {
        "content": "NewTerm",
        "sounds_like": ["new term"]
      }
    ]
  }
}
```

#### Allowed Mid-Session Fields

| Field              | Type   | Description                              |
|--------------------|--------|------------------------------------------|
| `max_delay`        | float  | Update the maximum processing delay      |
| `max_delay_mode`   | string | Update the delay mode                    |
| `additional_vocab` | array  | Replace the custom vocabulary list       |

Fields not listed above (e.g., `language`, `operating_point`, `diarization`) cannot be changed mid-session. Attempting to change them results in a `Warning` or `Error` message from the server.

---

## 3. Server-to-Client Messages

All server-to-client messages are JSON text frames.

### 3.1 RecognitionStarted

**Direction**: Server -> Client
**When Sent**: After the server processes `StartRecognition` and is ready to accept audio.

```json
{
  "message": "RecognitionStarted",
  "id": "abc123-session-id",
  "language_pack_info": {
    "adapted": false,
    "itn": true,
    "language_description": "English",
    "word_delimiter": " ",
    "writing_direction": "left-to-right"
  }
}
```

| Field                | Type   | Description                                        |
|----------------------|--------|----------------------------------------------------|
| `message`            | string | Always `"RecognitionStarted"`                      |
| `id`                 | string | Session ID for this recognition session            |
| `language_pack_info` | object | Information about the language pack being used      |

---

### 3.2 AudioAdded

**Direction**: Server -> Client
**When Sent**: After the server acknowledges receipt and buffering of audio data.

```json
{
  "message": "AudioAdded",
  "seq_no": 5
}
```

| Field     | Type    | Description                                            |
|-----------|---------|--------------------------------------------------------|
| `message` | string  | Always `"AudioAdded"`                                  |
| `seq_no`  | integer | Sequence number of the acknowledged audio frame        |

---

### 3.3 AddTranscript

**Direction**: Server -> Client
**When Sent**: When a final (non-partial) transcript segment is produced. These results are definitive and will not change.

```json
{
  "message": "AddTranscript",
  "format": "2.9",
  "metadata": {
    "start_time": 0.0,
    "end_time": 3.5,
    "transcript": "Hello, how are you today?"
  },
  "results": [
    {
      "type": "word",
      "start_time": 0.15,
      "end_time": 0.55,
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
      "type": "word",
      "start_time": 0.60,
      "end_time": 0.85,
      "alternatives": [
        {
          "content": "how",
          "confidence": 0.98,
          "language": "en",
          "speaker": "S1"
        }
      ]
    },
    {
      "type": "word",
      "start_time": 0.90,
      "end_time": 1.10,
      "alternatives": [
        {
          "content": "are",
          "confidence": 0.97,
          "language": "en",
          "speaker": "S1"
        }
      ]
    },
    {
      "type": "word",
      "start_time": 1.15,
      "end_time": 1.35,
      "alternatives": [
        {
          "content": "you",
          "confidence": 0.99,
          "language": "en",
          "speaker": "S1"
        }
      ]
    },
    {
      "type": "word",
      "start_time": 1.40,
      "end_time": 1.80,
      "alternatives": [
        {
          "content": "today",
          "confidence": 0.96,
          "language": "en",
          "speaker": "S1"
        }
      ]
    },
    {
      "type": "punctuation",
      "alternatives": [
        {
          "content": "?",
          "confidence": 0.95
        }
      ],
      "attaches_to": "previous"
    }
  ]
}
```

| Field      | Type   | Description                                          |
|------------|--------|------------------------------------------------------|
| `message`  | string | Always `"AddTranscript"`                             |
| `format`   | string | Format version (e.g., `"2.9"`)                       |
| `metadata` | object | Segment metadata (start_time, end_time, transcript)  |
| `results`  | array  | Array of result items (word, punctuation, entity)    |

#### Result Item Schema

```json
{
  "type": "word | punctuation | entity",
  "start_time": 0.15,
  "end_time": 0.55,
  "alternatives": [
    {
      "content": "Hello",
      "confidence": 0.99,
      "language": "en",
      "speaker": "S1"
    }
  ],
  "entity_class": "date",
  "attaches_to": "previous",
  "is_eos": false
}
```

| Field          | Type   | Presence        | Description                                           |
|----------------|--------|-----------------|-------------------------------------------------------|
| `type`         | string | Always          | `"word"`, `"punctuation"`, or `"entity"`              |
| `start_time`   | float  | word, entity    | Start time in seconds from stream start               |
| `end_time`     | float  | word, entity    | End time in seconds from stream start                 |
| `alternatives` | array  | Always          | Array of transcription alternatives                   |
| `entity_class` | string | entity only     | Entity type (e.g., `"date"`, `"person"`, `"location"`) |
| `attaches_to`  | string | punctuation     | `"previous"` or `"next"`                              |
| `is_eos`       | boolean| Optional        | True if this is an end-of-sentence marker             |

#### Alternative Schema

| Field        | Type   | Description                                         |
|--------------|--------|-----------------------------------------------------|
| `content`    | string | The transcribed text                                |
| `confidence` | float  | Confidence score between 0.0 and 1.0               |
| `language`   | string | Language code of the content                        |
| `speaker`    | string | Speaker label (e.g., `"S1"`, `"S2"`) when diarization is enabled |

---

### 3.4 AddPartialTranscript

**Direction**: Server -> Client
**When Sent**: When `enable_partials` is `true`. Sent as audio is being processed to show work-in-progress transcription. Partial results may change as more audio arrives.

The schema is identical to `AddTranscript`:

```json
{
  "message": "AddPartialTranscript",
  "format": "2.9",
  "metadata": {
    "start_time": 3.5,
    "end_time": 5.0,
    "transcript": "I'm doing"
  },
  "results": [
    {
      "type": "word",
      "start_time": 3.55,
      "end_time": 3.90,
      "alternatives": [
        {
          "content": "I'm",
          "confidence": 0.92,
          "language": "en",
          "speaker": "S1"
        }
      ]
    },
    {
      "type": "word",
      "start_time": 3.95,
      "end_time": 4.40,
      "alternatives": [
        {
          "content": "doing",
          "confidence": 0.88,
          "language": "en",
          "speaker": "S1"
        }
      ]
    }
  ]
}
```

Partial transcripts are superseded by subsequent `AddPartialTranscript` or `AddTranscript` messages covering the same time range. The client should replace displayed partial text when a new partial or final arrives for the same region.

---

### 3.5 AddTranslation

**Direction**: Server -> Client
**When Sent**: When `translation_config` is set in `StartRecognition`. Contains the final translated text for a finalized transcript segment.

```json
{
  "message": "AddTranslation",
  "language": "es",
  "format": "2.9",
  "metadata": {
    "start_time": 0.0,
    "end_time": 3.5,
    "transcript": "Hola, como estas hoy?"
  },
  "results": [
    {
      "type": "word",
      "start_time": 0.15,
      "end_time": 0.55,
      "alternatives": [
        {
          "content": "Hola",
          "confidence": 0.95,
          "language": "es"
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
    }
  ]
}
```

| Field      | Type   | Description                                           |
|------------|--------|-------------------------------------------------------|
| `message`  | string | Always `"AddTranslation"`                             |
| `language` | string | Target language code of the translation               |
| `format`   | string | Format version                                        |
| `metadata` | object | Segment metadata including full translated transcript |
| `results`  | array  | Translated result items                               |

---

### 3.6 AddPartialTranslation

**Direction**: Server -> Client
**When Sent**: When `translation_config.enable_partials` is `true`. Contains work-in-progress translation for audio currently being processed.

```json
{
  "message": "AddPartialTranslation",
  "language": "es",
  "format": "2.9",
  "metadata": {
    "start_time": 3.5,
    "end_time": 5.0,
    "transcript": "Estoy haciendo"
  },
  "results": [
    {
      "type": "word",
      "start_time": 3.55,
      "end_time": 3.90,
      "alternatives": [
        {
          "content": "Estoy",
          "confidence": 0.85,
          "language": "es"
        }
      ]
    },
    {
      "type": "word",
      "start_time": 3.95,
      "end_time": 4.40,
      "alternatives": [
        {
          "content": "haciendo",
          "confidence": 0.80,
          "language": "es"
        }
      ]
    }
  ]
}
```

Schema is the same as `AddTranslation` but with `"message": "AddPartialTranslation"`. Partial translations are superseded by subsequent partials or final translations for the same time range.

---

### 3.7 EndOfUtterance

**Direction**: Server -> Client
**When Sent**: When the server detects a natural break in speech (end of an utterance). This signals that the preceding `AddTranscript` messages form a complete utterance.

```json
{
  "message": "EndOfUtterance",
  "metadata": {
    "start_time": 0.0,
    "end_time": 3.5
  }
}
```

| Field      | Type   | Description                                       |
|------------|--------|---------------------------------------------------|
| `message`  | string | Always `"EndOfUtterance"`                         |
| `metadata` | object | Time range of the completed utterance             |

---

### 3.8 EndOfTranscript

**Direction**: Server -> Client
**When Sent**: After `EndOfStream` has been received and all remaining audio has been processed. This is the final message from the server, indicating it is safe for the client to close the WebSocket connection.

```json
{
  "message": "EndOfTranscript"
}
```

| Field     | Type   | Description                  |
|-----------|--------|------------------------------|
| `message` | string | Always `"EndOfTranscript"`   |

The client MUST wait for `EndOfTranscript` before closing the connection. Closing before this message may result in lost transcript data for audio that was still being processed.

---

### 3.9 AudioEventStarted

**Direction**: Server -> Client
**When Sent**: When an audio event (e.g., laughter, music) is detected starting. Requires `audio_events_config` in `StartRecognition`.

```json
{
  "message": "AudioEventStarted",
  "event": {
    "type": "laughter",
    "start_time": 45.0,
    "confidence": 0.82
  }
}
```

| Field   | Type   | Description                                     |
|---------|--------|-------------------------------------------------|
| `message` | string | Always `"AudioEventStarted"`                  |
| `event` | object | Event details including type, start_time, confidence |

---

### 3.10 AudioEventEnded

**Direction**: Server -> Client
**When Sent**: When a previously started audio event ends.

```json
{
  "message": "AudioEventEnded",
  "event": {
    "type": "laughter",
    "start_time": 45.0,
    "end_time": 47.5,
    "confidence": 0.82
  }
}
```

| Field   | Type   | Description                                     |
|---------|--------|-------------------------------------------------|
| `message` | string | Always `"AudioEventEnded"`                    |
| `event` | object | Event details including type, start_time, end_time, confidence |

---

### 3.11 Info

**Direction**: Server -> Client
**When Sent**: When the server has informational messages that are not errors or warnings. These may include session metadata or capability information.

```json
{
  "message": "Info",
  "type": "recognition_quality",
  "quality": "good",
  "reason": "Audio quality is sufficient for accurate transcription"
}
```

| Field     | Type   | Description                          |
|-----------|--------|--------------------------------------|
| `message` | string | Always `"Info"`                      |
| `type`    | string | Type of informational message        |
| Additional fields vary by `type`.                          |

---

### 3.12 Warning

**Direction**: Server -> Client
**When Sent**: When the server encounters a non-fatal issue that may affect transcription quality or behavior but does not terminate the session.

```json
{
  "message": "Warning",
  "type": "duration_limit_approaching",
  "reason": "Session approaching maximum duration limit",
  "duration_limit": 172800
}
```

| Field     | Type   | Description                             |
|-----------|--------|-----------------------------------------|
| `message` | string | Always `"Warning"`                      |
| `type`    | string | Warning type identifier                 |
| `reason`  | string | Human-readable explanation              |
| Additional fields vary by warning type.                     |

### Common Warning Types

| Type                          | Description                                       |
|-------------------------------|---------------------------------------------------|
| `duration_limit_approaching`  | Session nearing the 48-hour maximum duration       |
| `idle_timeout_approaching`    | No audio received recently, approaching idle limit |
| `unsupported_config_field`    | A config field was ignored (e.g., in SetRecognitionConfig) |

---

### 3.13 Error

**Direction**: Server -> Client
**When Sent**: When a fatal error occurs that terminates the recognition session. After an `Error` message, the server will close the WebSocket connection.

```json
{
  "message": "Error",
  "type": "invalid_message",
  "reason": "Received unexpected message type before StartRecognition"
}
```

| Field     | Type   | Description                             |
|-----------|--------|-----------------------------------------|
| `message` | string | Always `"Error"`                        |
| `type`    | string | Error type identifier                   |
| `reason`  | string | Human-readable explanation              |

### Common Error Types

| Type                        | Description                                                 |
|-----------------------------|-------------------------------------------------------------|
| `invalid_message`           | Message format is invalid or unexpected                     |
| `invalid_model`             | Requested language/model is not available                   |
| `invalid_config`            | Configuration parameters are invalid                        |
| `invalid_audio_type`        | Audio format does not match declared audio_format            |
| `not_authorised`            | Authentication failed or expired mid-session                |
| `insufficient_funds`        | Account has insufficient credit                              |
| `not_allowed`               | Operation not permitted for this account                    |
| `job_error`                 | Internal processing error                                   |
| `data_error`                | Audio data is corrupt or unprocessable                      |
| `buffer_error`              | Audio buffer overflow (sending audio too fast)              |
| `protocol_error`            | WebSocket protocol violation                                |
| `timelimit_exceeded`        | Session exceeded the maximum 48-hour duration               |

---

## 4. WebSocket Close Codes

When the server closes the WebSocket connection, it sends a close frame with one of the following codes:

| Close Code | Name                    | Description                                                    |
|------------|-------------------------|----------------------------------------------------------------|
| 1000       | Normal Closure          | Session ended normally (after EndOfTranscript)                 |
| 1003       | Unsupported Data        | Client sent an unsupported data type (e.g., text when binary expected) |
| 1008       | Policy Violation        | Authentication failure or policy violation                     |
| 1011       | Internal Error          | Server encountered an unexpected error                         |
| 4001       | Max Duration Exceeded   | Session exceeded the 48-hour maximum duration limit            |
| 4003       | Idle Timeout            | No audio data received within the 1-hour idle timeout          |
| 4004       | Duplicate Session       | Another session was started with the same credentials          |
| 4005       | Buffer Overflow         | Client sending audio faster than the server can process        |
| 4006       | Protocol Error          | Violation of the message protocol (e.g., missing StartRecognition) |
| 4013       | Insufficient Funds      | Account has run out of credit mid-session                      |

The client should handle close codes and surface them as typed errors to the caller. For codes 4003 (idle timeout) and 4001 (max duration), the client may allow the caller to reconnect with a new session.

---

## 5. Session Lifecycle

A complete real-time transcription session follows this sequence:

```
Client                                  Server
  |                                       |
  |--- WebSocket Connect (with auth) ---->|
  |<-- HTTP 101 Upgrade ------------------|
  |                                       |
  |--- StartRecognition (JSON) ---------->|
  |<-- RecognitionStarted (JSON) ---------|
  |                                       |
  |--- AddAudio (binary) --------------->|
  |<-- AudioAdded (JSON) ----------------|
  |--- AddAudio (binary) --------------->|
  |<-- AudioAdded (JSON) ----------------|
  |<-- AddPartialTranscript (JSON) ------|
  |--- AddAudio (binary) --------------->|
  |<-- AudioAdded (JSON) ----------------|
  |<-- AddTranscript (JSON) -------------|
  |<-- AddTranslation (JSON) ------------|  (if translation enabled)
  |<-- EndOfUtterance (JSON) ------------|
  |                                       |
  |  ... more audio/transcript cycles ... |
  |                                       |
  |--- ForceEndOfUtterance (JSON) ------>|  (optional, forces finalization)
  |<-- AddTranscript (JSON) -------------|
  |<-- EndOfUtterance (JSON) ------------|
  |                                       |
  |--- EndOfStream (JSON) -------------->|
  |<-- AddTranscript (JSON) -------------|  (final remaining audio)
  |<-- EndOfUtterance (JSON) ------------|
  |<-- EndOfTranscript (JSON) -----------|
  |                                       |
  |--- WebSocket Close ----------------->|
  |<-- WebSocket Close (1000) -----------|
```

### Key Rules

1. `StartRecognition` MUST be the first message after connection.
2. Audio MUST be sent as binary frames (not JSON-wrapped).
3. The client MUST track a sequence number for each audio frame sent.
4. `EndOfStream` MUST include `last_seq_no` matching the last audio frame sequence number.
5. The client MUST NOT close the connection until `EndOfTranscript` is received.
6. `ForceEndOfUtterance` can be sent at any time during an active session.
7. `SetRecognitionConfig` can be sent at any time during an active session (only allowed fields).
8. If the server sends `Error`, the session is terminated and the connection will close.

---

## 6. Session Limits

| Limit                    | Value        | Description                                           |
|--------------------------|--------------|-------------------------------------------------------|
| Maximum session duration | 48 hours     | After 48 hours the server closes the connection (4001)|
| Idle timeout             | 1 hour       | If no audio is sent for 1 hour, the server closes (4003) |
| Maximum audio chunk size | 1 MB         | Individual binary frames should not exceed 1 MB       |
| Concurrent sessions      | Account-based| Varies by account tier; exceeding returns 429 on connect |

The server sends `Warning` messages as limits approach, giving the client time to gracefully end the session if needed.
