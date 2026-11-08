package a

import "net/http"

type router struct{}

// HTTP GET handlers have the verb in the name.
func GetUser(w http.ResponseWriter, r *http.Request) {}

func (router) GetThing(r *http.Request) {}

func GetWriter(w http.ResponseWriter) {}

func (*router) getBoth(id int, w http.ResponseWriter, r *http.Request) {}

// An alias for either type counts as that type.
type (
	writer  = http.ResponseWriter
	request = *http.Request
)

func GetAliased(w writer) {}

func GetRequest(r request) {}

// Only the parameters count: a result is not a parameter, and the request
// passed by value or any other http type is not the handler's pair.
func GetResult() http.ResponseWriter { return nil } // want `^GetResult has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func GetVariadic(prefix string, rs ...*http.Request) {} // want `^GetVariadic has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func GetByValue(r http.Request) {} // want `^GetByValue has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func GetHandler(h http.Handler) {} // want `^GetHandler has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func GetPointerWriter(w *http.ResponseWriter) {} // want `^GetPointerWriter has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func GetURL(u *http.Cookie) {} // want `^GetURL has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// A defined type over an http type is not that type.
type myWriter http.ResponseWriter

func GetMine(w myWriter) {} // want `^GetMine has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// An interface method taking the pair is an HTTP getter too.
type page interface {
	GetPage(w http.ResponseWriter, r *http.Request)
	GetSize(n int) int // want `^GetSize has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

// Only net/http's types count: a type of the same name declared elsewhere, and
// a type with no package at all, do not.
type Request struct{}

type ResponseWriter interface{ Header() int }

func GetOwnRequest(r *Request) {} // want `^GetOwnRequest has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func GetOwnWriter(w ResponseWriter) {} // want `^GetOwnWriter has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

func GetError(err error) {} // want `^GetError has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`

// An alias behind the pointer counts as well.
type requestValue = http.Request

func GetPointerAlias(r *requestValue) {}
