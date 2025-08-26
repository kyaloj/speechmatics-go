# Speechmatics API Changes

## Overview

This document describes the changes made to align the `speechmatics-go` client with the latest Speechmatics API requirements. The previous implementation was causing HTTP 400 errors due to incompatible configuration parameters.

## Changes Made

### 1. Diarization Parameter Format

**Before**: The diarization parameter was sent as a boolean value.
```go
DiarizationEnabled: bool `json:"diarization,omitempty"`
```

**After**: Changed to a string value with "speaker" as the value when enabled.
```go
Diarization: string `json:"diarization,omitempty"`
```

### 2. Removed Unsupported Parameters

The following parameters were rejected by the API:

- **punctuation_overhaul**: This parameter is no longer supported
- **topics_model**: The API returned an error indicating this parameter is not allowed

### 3. Sentiment Analysis Configuration

**Before**: Used separate parameters for enabling sentiment and controlling sensitivity.
```go
SentimentAnalysis: bool `json:"sentiment_analysis,omitempty"`
SentimentSensitivity: string `json:"sentiment_sensitivity,omitempty"`
```

**After**: Replaced with a single `operating_point` parameter.
```go
OperatingPoint: string `json:"operating_point,omitempty"`
```

When sentiment analysis is enabled, we now set `operating_point` to "standard".

## API Response Example

The successful API response after these changes:

```json
{
  "job": {
    "config": {
      "transcription_config": {
        "additional_vocab": [
          {
            "content": "Speechmatics"
          },
          {
            "content": "transcription"
          }
        ],
        "diarization": "speaker",
        "enable_entities": true,
        "language": "en",
        "operating_point": "standard"
      },
      "type": "transcription"
    },
    "created_at": "2025-08-26T04:55:11.310Z",
    "data_name": "505121120548.wav",
    "duration": 117,
    "id": "93gk0e063i",
    "status": "done"
  }
}
```

## Notes

- The API appears to have been updated, and some previously supported parameters are no longer recognized
- Topic detection functionality may not be fully supported in the current API version
- Command-line flags still use the previous naming convention for backward compatibility, but the code now maps these to the correct API parameters

## References

For the most up-to-date information, consult the official Speechmatics API documentation.