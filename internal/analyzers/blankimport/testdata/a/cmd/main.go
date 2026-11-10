// Command cmd blank-imports a package with a justification: package main is exempt.
package main

import _ "image/png" // registers the PNG decoder

func main() {}
