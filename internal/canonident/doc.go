// Package canonident holds the signatures Effective Go's canonical method names
// have in the standard library: Read and Write (io.Reader and io.Writer), Close
// (io.Closer), Flush (bufio.Writer.Flush and the standard library's other
// Flush() error methods; no exported interface declares it) and String
// (fmt.Stringer).
package canonident
