package bookmark

import (
	"github.com/zhashkevych/go-clean-architecture/pkg/errors"
)

var ErrBookmarkNotFound = errors.New(errors.BookmarkNotFound, 404, "bookmark not found")
