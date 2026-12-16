# Changelog

## [v5.6.0] - 2026-12-14
### Added
- **`Mode5Mode5Nationality`** — new enum covering the nationalities and alliances (such as NATO and the UN) reported in Mode 5 interrogation responses, with `NewMode5Mode5NationalityFromString()` and `Ptr()` helpers.
- **`Mode5.Mode5Nationality`** — new optional field, with `GetMode5Nationality()` and `SetMode5Nationality()` accessors, that combines with the Mode 5 platform ID to give a unique asset ID for IFF/SIF.
- **`TaskCreation.SuppressDelivery`** — new optional field, with `SetSuppressDelivery()`, that stores a task as `STATUS_SENT` without delivering it, for reporting a task the assignee already holds.

### Changed
- **`Objects.GetObject`** — HTTP 507 responses now return a typed `InsufficientStorageError`, and the documentation now explains how nodes pull objects and apply size limits.
- **`Objects.UploadObject`** — requests now send a `Content-Type: application/octet-stream` header, and the documentation now explains the configurable object size limit (1 GiB to 100 GiB) and the HTTP 413 response.
- **`NewClient`** — now panics if the `Server` option contains characters other than letters, digits, `-`, `.`, `_`, or `~`.
- **OAuth token requests** — the token endpoint no longer receives the client's Bearer token.

## [v5.5.0] - 2026-11-09
### Added
- **`CameraConfiguration`** — new type that reports a camera sensor's zoom state through an optional `ZoomPercentage` (0-100), with `GetZoomPercentage()` and `SetZoomPercentage()` accessors.
- **`Sensor.CameraConfiguration`** — new optional field, with `GetCameraConfiguration()` and `SetCameraConfiguration()` accessors, that exposes camera zoom state for camera sensors.

### Changed
- **Client method examples** — godoc examples across all clients now show how to capture return values and errors.
- **`CreateIngressStreamRequest.IngressID`** — documentation now states that only letters, digits, and the characters `.`, `_`, `-`, and `/` are allowed.

## [v5.4.0] - 2026-10-30
### Added
- **`Tasks.SendManualControlFrame`** — new endpoint that sends a single manual control frame, such as joystick input, to a task that is executing, using client-managed session epochs and sequence numbers.
- **`ManualControlFrameRequest`** and **`ManualControlFrameResponse`** — new request and response types for the endpoint. The request includes `TaskID`, `SessionEpochMicros`, `Sequence`, and `Specification` fields with setters.
- **`ConflictError`** — new typed error for HTTP 409 responses, carrying a `task.Error` body accessible through `GetBody()`.

## [v5.3.0] - 2026-10-27
### Added
- **`TaskStatus.EndTime`** — new optional field, with `GetEndTime()` and `SetEndTime()` accessors, recording when a task finished execution.
- **`Ptr`** — new generic helper that returns a pointer to any value, e.g. `Ptr(42)` or `Ptr("name")`.

## [v5.2.0] - 2026-10-16
### Added
- **`GetBody()`** — nil-safe accessor added to all error types returning the `GoogleRPCStatus` response body.
- **`TaskStatus.LastUpdateTime`** — new optional field with `GetLastUpdateTime()` and `SetLastUpdateTime()` accessors tracking when a task status last changed.
- **`WithEventDiscriminator`** — now accepts optional variadic `envelopeEvents` to wrap matching SSE events in envelope-style union variants.
- **`EnvelopeEvents`** — new streaming parameter that forwards envelope event names to the event discriminator.

### Changed
- **Error decoding** — now supports 4XX and 5XX wildcard matching so unmapped status codes resolve to typed client or server errors.
- **`ExtractExtraProperties`** — extra properties matching a declared field name case-insensitively are now dropped to avoid overriding declared fields.
- **`TaskStreamRequestTaskType`** — union deserialization now uses key-based matching for more accurate variant selection.
- **`DateTime.MarshalJSON` / `Date.UnmarshalJSON`** — now serialize using RFC3339Nano and accept RFC3339 plus additional date-time layouts respectively.
- **Request body merging** — JSON bodies now merge properties with deterministic key ordering, and context cancellation only errors on unfinished response bodies.

## [5.1.0] - 2026-09-15

### Added
- **`ExecutionConstraints`** — new type with `StartAfter` and `CompleteBefore` fields describing when an agent may execute a task after delivery.
- **`ExecutionConstraints`** field with getters and setters (`GetExecutionConstraints()` / `SetExecutionConstraints()`) added to `Task` and `TaskCreation`.
- **`ExplicitFieldsFromJSON`** — internal helper that computes the explicit-fields bitmask from a raw JSON object.

### Changed
- **`HandleExplicitFields`** — now supports wrapper structs whose fields shadow an embedded struct, preserving overridden serialization (such as custom date formats) when removing `omitempty`.
- **`DeliveryConstraints`** — field documentation clarified to describe Lattice delivery scheduling to the agent.

## [5.0.0] - 2026-09-04

### Breaking Changes
- **`client.Video.Video.*`** — video client access flattened; replace `client.Video.Video.ListEgressStreams(...)` with `client.Video.ListEgressStreams(...)`.
- **Video request/response types** — moved from the `video` package to the root `Lattice` package; replace `video.ListEgressStreamsRequest` (and `RtspSettings`, `SrtSettings`, `MpegTsSettings`, etc.) with their `Lattice.*` equivalents.

### Added
- **`DeliveryConstraints.RequireAcknowledgement`** — new optional boolean field with getter/setter accessors requiring an agent to acknowledge a task before it is considered delivered.
- **`DeliveryErrorCode.DELIVERY_ERROR_CODE_NOT_ACKNOWLEDGED`** — new enum value for tasks that fail acknowledgement.
- **`GoogleRPCStatus`** — new type modeling gRPC-style status errors with `Code`, `Message`, and `Details` fields plus accessors.
- **`PlatformSubcomponents`** — new group type with accessors and JSON serialization, exposed via the new `GroupDetails.PlatformSubcomponents` field.

### Changed
- **Per-endpoint error handling** — each operation now maps its specific HTTP status codes (e.g. `404 NotFoundError`, `413 ContentTooLargeError`, `507 InsufficientStorageError`) to typed errors instead of a shared error set.
- **MPEG-TS ingress documentation** — clarifies that MPEG-TS is supported only at the edge in closed networks and may be disabled in cloud deployments, with fallback to RTSP or SRT.

## [4.25.0] - 2026-09-03

**Added**

* client.Video — new video client (with video.Client and video.RawClient) wired into the root Client for managing live video streams.
* Egress stream operations — ListEgressStreams, CreateEgressStream, GetEgressStream, and DeleteEgressStream for full egress stream lifecycle management.
* Ingress stream operations — ListIngressStreams, CreateIngressStream, GetIngressStream, and DeleteIngressStream for full ingress stream lifecycle management.
* Video streaming types — request/response models including IngressStream, EgressStream, their wrappers, transport settings (MpegTsSettings, RtspSettings, SrtSettings and related ingress/egress types), and the IngressStreamStatus enum with lifecycle states.
* Video error types — BadRequestError, UnauthorizedError, ForbiddenError, NotFoundError, ConflictError, TooManyRequestsError, ServiceUnavailableError, and InternalServerError mapped to HTTP status codes.

## [4.24.0] - 2026-08-26

## [4.23.1] - 2026-08-21

## [4.23.0] - 2026-08-20

## [4.22.0] - 2026-07-29

## [4.21.0] - 2026-07-22

## [v4.20.0] - 2026-07-21

## [4.19.0] - 2026-07-16

## [v4.18.1] - 2026-07-14

