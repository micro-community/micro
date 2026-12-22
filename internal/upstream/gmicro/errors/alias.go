package errors

import pb "github.com/micro-community/micro/v6/proto/errors"

// Error and MultiError reuse the repository-owned proto model to avoid
// registering a duplicate errors.proto descriptor from the upstream copy.
type Error = pb.Error
type MultiError = pb.MultiError
