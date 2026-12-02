package assignment

import (
	apiv1alpha2 "fast-sandbox/api/v1alpha2"
	"fast-sandbox/internal/observability"
	fastletapi "fast-sandbox/internal/protocol/fastlet"
)

const (
	AnnotationRootfsBootDigest = "fast-sandbox.io/rootfs-boot-digest"
	// SnapshotCleanupFinalizer protects published OCI artifacts until deletion succeeds.
	SnapshotCleanupFinalizer = "sandbox.fast.io/snapshot-cleanup"
	// AnnotationSnapshotPoolRef pins the credential scope independently of the source Sandbox.
	AnnotationSnapshotPoolRef = "sandbox.fast.io/snapshot-pool-ref"
	// LabelCreatedBy records which component created the sandbox.
	LabelCreatedBy = "sandbox.fast.io/created-by"
	// AnnotationRequestID stores the FastPath Create idempotency key.
	AnnotationRequestID = "sandbox.fast.io/request-id"
	// AnnotationCreateSpecHash binds a request ID to its immutable create intent.
	AnnotationCreateSpecHash = "sandbox.fast.io/create-spec-hash"
	// AnnotationTraceParent persists the W3C traceparent of the API request
	// behind an intent a Controller reconcile converges under WithoutTracing:
	// a SandboxSnapshot (triggered by the Fast-Path or the Controller) or a
	// Sandbox being paused (always triggered by the Controller). The trigger
	// continues that request's trace instead of running the worker under an
	// unsampled context. AnnotationTraceState carries the tracestate that rode
	// with it; both travel together (see PersistTrace / PersistedTrace).
	AnnotationTraceParent = "sandbox.fast.io/traceparent"
	AnnotationTraceState  = "sandbox.fast.io/tracestate"
	// AnnotationResourcePolicyHash identifies the Pool policy used to derive
	// the diagnostic request projection.
	AnnotationResourcePolicyHash    = "fast-sandbox.io/resource-policy-hash"
	AnnotationResolvedRequestCPU    = "fast-sandbox.io/resolved-request-cpu"
	AnnotationResolvedRequestMemory = "fast-sandbox.io/resolved-request-memory"
	AnnotationResolvedLimitCPU      = "fast-sandbox.io/resolved-limit-cpu"
	AnnotationResolvedLimitMemory   = "fast-sandbox.io/resolved-limit-memory"
)

// ResolvedResourceAnnotations returns the canonical diagnostic projection of
// one resolved ResourceAware request. The immutable assignment remains the
// execution contract; these annotations make the derived values inspectable.
func ResolvedResourceAnnotations(policyHash string, resources *fastletapi.ResolvedSandboxResources) map[string]string {
	if resources == nil {
		return nil
	}
	return map[string]string{
		AnnotationResourcePolicyHash:    policyHash,
		AnnotationResolvedRequestCPU:    resources.Requests.CPU,
		AnnotationResolvedRequestMemory: resources.Requests.Memory,
		AnnotationResolvedLimitCPU:      resources.Limits.CPU,
		AnnotationResolvedLimitMemory:   resources.Limits.Memory,
	}
}

// ProjectResolvedResourceAnnotations applies the canonical diagnostic
// projection before a new Sandbox is persisted.
func ProjectResolvedResourceAnnotations(sandbox *apiv1alpha2.Sandbox, policyHash string, resources *fastletapi.ResolvedSandboxResources) {
	if sandbox == nil {
		return
	}
	annotations := ResolvedResourceAnnotations(policyHash, resources)
	if len(annotations) == 0 {
		return
	}
	if sandbox.Annotations == nil {
		sandbox.Annotations = make(map[string]string, len(annotations))
	}
	for name, value := range annotations {
		sandbox.Annotations[name] = value
	}
}

// PersistTrace stores a request's W3C trace context on annotations (both
// fields, allocating a nil map) and returns the map to assign back; the state
// is written only when present. Callers pass only a sampled request trace
// (observability.SampledTrace).
func PersistTrace(annotations map[string]string, trace observability.TraceContext) map[string]string {
	if annotations == nil {
		annotations = map[string]string{}
	}
	annotations[AnnotationTraceParent] = trace.Parent
	if trace.State != "" {
		annotations[AnnotationTraceState] = trace.State
	}
	return annotations
}

// PersistedTrace reads back what PersistTrace stored; an absent trace yields
// a zero value that observability.ContinueTrace leaves untouched.
func PersistedTrace(annotations map[string]string) observability.TraceContext {
	return observability.TraceContext{
		Parent: annotations[AnnotationTraceParent],
		State:  annotations[AnnotationTraceState],
	}
}

// ClearTrace removes a persisted request trace once its intent is consumed
// or cancelled, so the annotations claim a trace only while one is pending.
func ClearTrace(annotations map[string]string) {
	delete(annotations, AnnotationTraceParent)
	delete(annotations, AnnotationTraceState)
}
