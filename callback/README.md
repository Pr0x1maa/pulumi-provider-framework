# package `callback`

This package contains the callback interface that providers can override.
Providers should embed the `UnimplementedProviderCallback` struct to ensure
that the default implementation of callback methods are always available
on the provider.

**Important**:

- The only callback method that providers are _required_ to implement is
`GetAuthorizationHeader`.
- While not strictly necessary, you might also want to implement
`OnConfigure`.

## Already absent resources

A provider callback can also implement `DeleteNotFoundPolicy`. Return true
from `AllowNotFoundOnDelete` for the resource type tokens whose DELETE
endpoints use HTTP 404 to report that a resource is already absent. An accepted
404 completes the delete and runs `OnPostDelete`.
