package a

import "context"

func helper(c context.Context) {} // want `context.Context parameter "c" is not named ctx`
