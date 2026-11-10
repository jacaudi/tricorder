package canonident

import (
	"go/token"
	"go/types"
)

// Signature returns the signature, without receiver, that the canonical method
// name has in the standard library (io.Reader.Read, io.Writer.Write,
// io.Closer.Close, bufio.Writer.Flush, fmt.Stringer.String), or nil when name is not
// canonical. Parameters and results are unnamed. Compare it with
// types.Identical, which ignores names; a variadic parameter makes a different
// signature.
func Signature(name string) *types.Signature { //nolint:tricorder // strenum: name is a method name read from source, looked up against the standard library's canonical ones
	errType := types.Universe.Lookup("error").Type()
	switch name {
	case "Read", "Write":
		// The universe's byte, not uint8's Basic, so the signature prints as []byte.
		bytes := types.NewSlice(types.Universe.Lookup("byte").Type())
		return signature([]types.Type{bytes}, types.Typ[types.Int], errType)
	case "Close", "Flush":
		return signature(nil, errType)
	case "String":
		return signature(nil, types.Typ[types.String])
	}
	return nil
}

func signature(params []types.Type, results ...types.Type) *types.Signature {
	tuple := func(ts []types.Type) *types.Tuple {
		vars := make([]*types.Var, len(ts))
		for i, t := range ts {
			vars[i] = types.NewVar(token.NoPos, nil, "", t)
		}
		return types.NewTuple(vars...)
	}
	return types.NewSignatureType(nil, nil, nil, tuple(params), tuple(results), false)
}
