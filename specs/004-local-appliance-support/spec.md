# Feature: Local Appliance Support

## Overview
Support Speechmatics local/on-premise batch appliance (Docker container running in HTTP mode). The local appliance differs from the cloud API in three key ways:
1. No authentication required (no Bearer token)
2. Job IDs are client-generated (alphanumeric)
3. Job submissions require an additional `job_info` multipart form field

## Local Appliance Details
- Docker: `speechmaticspublic.azurecr.io/batch-asr-transcriber-en:14.8.0 --run-mode http`
- Endpoint: `http://127.0.0.1:18000/v2/jobs`
- No auth header required
- Client must generate alphanumeric job IDs
- Submissions require `job_info` form field with JSON: `{"id":"<job_id>","created_at":"<iso8601>","data_name":"<filename>","duration":30}`

## Requirements
1. Add `NoAuth` AuthProvider that returns empty token and skips Authorization header
2. Add `ApplianceMode` flag to BatchClient to enable local appliance behavior
3. When in appliance mode, `SubmitJob` generates an alphanumeric job ID and includes `job_info` form field
4. CLI: add `--appliance` flag to batch submit that enables appliance mode
5. CLI: when `--appliance` is set and `--auth-mode` is not explicitly set, default to no-auth
6. All existing cloud API behavior remains unchanged (backward compatible)
