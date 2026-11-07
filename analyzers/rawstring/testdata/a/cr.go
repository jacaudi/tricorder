package a

// CR keeps a carriage return a raw string would drop.
// The next line holds a bare CR byte (0x0d) inside the literal; do not normalise it.
const CR = "say \"hi\""
