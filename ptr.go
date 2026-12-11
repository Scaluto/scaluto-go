package scaluto

// Ptr returns a pointer to v — a small convenience for the API's optional
// fields that are typed as pointers (e.g. *bool, *int) to distinguish
// "not sent" from the zero value, since Go has no literal pointer syntax:
//
//	client.Workflows.Update(ctx, id, scaluto.SaveWorkflowRequest{Enabled: scaluto.Ptr(false)})
func Ptr[T any](v T) *T { return &v }
