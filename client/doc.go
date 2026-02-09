// Package client provides HTTP and WebSocket clients for the Speechmatics speech-to-text API.
//
// The package contains two client implementations:
//   - BatchClient: For submitting and managing batch transcription jobs via HTTP
//   - RealTimeClient: For real-time transcription via WebSocket
//
// Both clients share a common authentication layer via the AuthProvider interface,
// which supports direct API key authentication and JWT temporary key authentication.
package client
