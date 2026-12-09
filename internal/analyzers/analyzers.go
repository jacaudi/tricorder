package analyzers

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/analyzers/appendclone"
	"github.com/jacaudi/tricorder/internal/analyzers/assertreuse"
	"github.com/jacaudi/tricorder/internal/analyzers/benchloop"
	"github.com/jacaudi/tricorder/internal/analyzers/blankimport"
	"github.com/jacaudi/tricorder/internal/analyzers/blankvar"
	"github.com/jacaudi/tricorder/internal/analyzers/boolassert"
	"github.com/jacaudi/tricorder/internal/analyzers/boundarycopy"
	"github.com/jacaudi/tricorder/internal/analyzers/buildererr"
	"github.com/jacaudi/tricorder/internal/analyzers/canonmethod"
	"github.com/jacaudi/tricorder/internal/analyzers/chainlen"
	"github.com/jacaudi/tricorder/internal/analyzers/chandir"
	"github.com/jacaudi/tricorder/internal/analyzers/clearloop"
	"github.com/jacaudi/tricorder/internal/analyzers/cmddoc"
	"github.com/jacaudi/tricorder/internal/analyzers/cmpor"
	"github.com/jacaudi/tricorder/internal/analyzers/cobractx"
	"github.com/jacaudi/tricorder/internal/analyzers/cobrahelp"
	"github.com/jacaudi/tricorder/internal/analyzers/cobraout"
	"github.com/jacaudi/tricorder/internal/analyzers/cobrarune"
	"github.com/jacaudi/tricorder/internal/analyzers/cobravar"
	"github.com/jacaudi/tricorder/internal/analyzers/constbytes"
	"github.com/jacaudi/tricorder/internal/analyzers/ctorname"
	"github.com/jacaudi/tricorder/internal/analyzers/ctxerr"
	"github.com/jacaudi/tricorder/internal/analyzers/ctxname"
	"github.com/jacaudi/tricorder/internal/analyzers/ctxtype"
	"github.com/jacaudi/tricorder/internal/analyzers/deletefunc"
	"github.com/jacaudi/tricorder/internal/analyzers/docphrase"
	"github.com/jacaudi/tricorder/internal/analyzers/emptyslice"
	"github.com/jacaudi/tricorder/internal/analyzers/enumgroup"
	"github.com/jacaudi/tricorder/internal/analyzers/enumstringer"
	"github.com/jacaudi/tricorder/internal/analyzers/enumtext"
	"github.com/jacaudi/tricorder/internal/analyzers/errstrcmp"
	"github.com/jacaudi/tricorder/internal/analyzers/errstring"
	"github.com/jacaudi/tricorder/internal/analyzers/errunwrap"
	"github.com/jacaudi/tricorder/internal/analyzers/examplefile"
	"github.com/jacaudi/tricorder/internal/analyzers/fatalloop"
	"github.com/jacaudi/tricorder/internal/analyzers/fieldcompare"
	"github.com/jacaudi/tricorder/internal/analyzers/fieldiface"
	"github.com/jacaudi/tricorder/internal/analyzers/flagname"
	"github.com/jacaudi/tricorder/internal/analyzers/getter"
	"github.com/jacaudi/tricorder/internal/analyzers/gofatal"
	"github.com/jacaudi/tricorder/internal/analyzers/golife"
	"github.com/jacaudi/tricorder/internal/analyzers/gotwant"
	"github.com/jacaudi/tricorder/internal/analyzers/httptimeout"
	"github.com/jacaudi/tricorder/internal/analyzers/ifacename"
	"github.com/jacaudi/tricorder/internal/analyzers/ifassign"
	"github.com/jacaudi/tricorder/internal/analyzers/importalias"
	"github.com/jacaudi/tricorder/internal/analyzers/inband"
	"github.com/jacaudi/tricorder/internal/analyzers/initstyle"
	"github.com/jacaudi/tricorder/internal/analyzers/integtag"
	"github.com/jacaudi/tricorder/internal/analyzers/libloglevel"
	"github.com/jacaudi/tricorder/internal/analyzers/libpanic"
	"github.com/jacaudi/tricorder/internal/analyzers/linebreak"
	"github.com/jacaudi/tricorder/internal/analyzers/lockdefer"
	"github.com/jacaudi/tricorder/internal/analyzers/logandreturn"
	"github.com/jacaudi/tricorder/internal/analyzers/mainexit"
	"github.com/jacaudi/tricorder/internal/analyzers/minmaxloop"
	"github.com/jacaudi/tricorder/internal/analyzers/mustcall"
	"github.com/jacaudi/tricorder/internal/analyzers/mutexfield"
	"github.com/jacaudi/tricorder/internal/analyzers/namecase"
	"github.com/jacaudi/tricorder/internal/analyzers/namerepeat"
	"github.com/jacaudi/tricorder/internal/analyzers/newval"
	"github.com/jacaudi/tricorder/internal/analyzers/nocopy"
	"github.com/jacaudi/tricorder/internal/analyzers/nogoinctor"
	"github.com/jacaudi/tricorder/internal/analyzers/nolintdupl"
	"github.com/jacaudi/tricorder/internal/analyzers/omitzeronum"
	"github.com/jacaudi/tricorder/internal/analyzers/oncefunc"
	"github.com/jacaudi/tricorder/internal/analyzers/optionstyle"
	"github.com/jacaudi/tricorder/internal/analyzers/persistflag"
	"github.com/jacaudi/tricorder/internal/analyzers/pkgdocfile"
	"github.com/jacaudi/tricorder/internal/analyzers/printfname"
	"github.com/jacaudi/tricorder/internal/analyzers/printfstyle"
	"github.com/jacaudi/tricorder/internal/analyzers/ptrparam"
	"github.com/jacaudi/tricorder/internal/analyzers/ptrstringer"
	"github.com/jacaudi/tricorder/internal/analyzers/rawstring"
	"github.com/jacaudi/tricorder/internal/analyzers/recvname"
	"github.com/jacaudi/tricorder/internal/analyzers/refrecv"
	"github.com/jacaudi/tricorder/internal/analyzers/reqboiler"
	"github.com/jacaudi/tricorder/internal/analyzers/resultname"
	"github.com/jacaudi/tricorder/internal/analyzers/reverseloop"
	"github.com/jacaudi/tricorder/internal/analyzers/secretfield"
	"github.com/jacaudi/tricorder/internal/analyzers/sigchan"
	"github.com/jacaudi/tricorder/internal/analyzers/sliceindex"
	"github.com/jacaudi/tricorder/internal/analyzers/sortedkeys"
	"github.com/jacaudi/tricorder/internal/analyzers/sprintfbytes"
	"github.com/jacaudi/tricorder/internal/analyzers/srvtimeout"
	"github.com/jacaudi/tricorder/internal/analyzers/strenum"
	"github.com/jacaudi/tricorder/internal/analyzers/strenumcodec"
	"github.com/jacaudi/tricorder/internal/analyzers/subtestname"
	"github.com/jacaudi/tricorder/internal/analyzers/tablerow"
	"github.com/jacaudi/tricorder/internal/analyzers/testdouble"
	"github.com/jacaudi/tricorder/internal/analyzers/testifymix"
	"github.com/jacaudi/tricorder/internal/analyzers/testpanic"
	"github.com/jacaudi/tricorder/internal/analyzers/testrelpath"
	"github.com/jacaudi/tricorder/internal/analyzers/timeunit"
	"github.com/jacaudi/tricorder/internal/analyzers/tlsfloor"
	"github.com/jacaudi/tricorder/internal/analyzers/txrollback"
	"github.com/jacaudi/tricorder/internal/analyzers/typealias"
	"github.com/jacaudi/tricorder/internal/analyzers/typednilerr"
	"github.com/jacaudi/tricorder/internal/analyzers/versionvars"
	"github.com/jacaudi/tricorder/internal/analyzers/xtestfunc"
	"github.com/jacaudi/tricorder/internal/analyzers/yodaconst"
)

// All returns every tricorder analyzer, one per rule. Adding a rule means
// adding one line here; no other analyzer changes.
func All() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		appendclone.Analyzer,
		assertreuse.Analyzer,
		benchloop.Analyzer,
		blankimport.Analyzer,
		blankvar.Analyzer,
		boolassert.Analyzer,
		boundarycopy.Analyzer,
		buildererr.Analyzer,
		canonmethod.Analyzer,
		chainlen.Analyzer,
		chandir.Analyzer,
		clearloop.Analyzer,
		cmddoc.Analyzer,
		cmpor.Analyzer,
		cobractx.Analyzer,
		cobrahelp.Analyzer,
		cobraout.Analyzer,
		cobrarune.Analyzer,
		cobravar.Analyzer,
		constbytes.Analyzer,
		ctorname.Analyzer,
		ctxerr.Analyzer,
		ctxname.Analyzer,
		ctxtype.Analyzer,
		deletefunc.Analyzer,
		docphrase.Analyzer,
		emptyslice.Analyzer,
		enumgroup.Analyzer,
		enumstringer.Analyzer,
		enumtext.Analyzer,
		errstrcmp.Analyzer,
		errstring.Analyzer,
		errunwrap.Analyzer,
		examplefile.Analyzer,
		fatalloop.Analyzer,
		fieldcompare.Analyzer,
		fieldiface.Analyzer,
		flagname.Analyzer,
		getter.Analyzer,
		gofatal.Analyzer,
		golife.Analyzer,
		gotwant.Analyzer,
		httptimeout.Analyzer,
		ifacename.Analyzer,
		ifassign.Analyzer,
		importalias.Analyzer,
		inband.Analyzer,
		initstyle.Analyzer,
		integtag.Analyzer,
		libloglevel.Analyzer,
		libpanic.Analyzer,
		linebreak.Analyzer,
		lockdefer.Analyzer,
		logandreturn.Analyzer,
		mainexit.Analyzer,
		minmaxloop.Analyzer,
		mustcall.Analyzer,
		mutexfield.Analyzer,
		namecase.Analyzer,
		namerepeat.Analyzer,
		newval.Analyzer,
		nocopy.Analyzer,
		nogoinctor.Analyzer,
		nolintdupl.Analyzer,
		omitzeronum.Analyzer,
		oncefunc.Analyzer,
		optionstyle.Analyzer,
		persistflag.Analyzer,
		pkgdocfile.Analyzer,
		printfname.Analyzer,
		printfstyle.Analyzer,
		ptrparam.Analyzer,
		ptrstringer.Analyzer,
		rawstring.Analyzer,
		recvname.Analyzer,
		refrecv.Analyzer,
		reqboiler.Analyzer,
		resultname.Analyzer,
		reverseloop.Analyzer,
		secretfield.Analyzer,
		sigchan.Analyzer,
		sliceindex.Analyzer,
		sortedkeys.Analyzer,
		sprintfbytes.Analyzer,
		srvtimeout.Analyzer,
		strenum.Analyzer,
		strenumcodec.Analyzer,
		subtestname.Analyzer,
		tablerow.Analyzer,
		testdouble.Analyzer,
		testifymix.Analyzer,
		testpanic.Analyzer,
		testrelpath.Analyzer,
		timeunit.Analyzer,
		tlsfloor.Analyzer,
		txrollback.Analyzer,
		typealias.Analyzer,
		typednilerr.Analyzer,
		versionvars.Analyzer,
		xtestfunc.Analyzer,
		yodaconst.Analyzer,
	}
}

// Select returns All minus the analyzers named in disable. Every name in
// disable must be a known rule ID; an unknown name is an error that lists
// the valid IDs, so a typo fails loudly instead of silently enabling a rule.
func Select(disable []string) ([]*analysis.Analyzer, error) {
	all := All()
	valid := make([]string, 0, len(all))
	for _, a := range all {
		valid = append(valid, a.Name)
	}
	for _, name := range disable {
		if !slices.Contains(valid, name) {
			slices.Sort(valid)
			return nil, fmt.Errorf("tricorder: unknown rule %q in disable; valid rules: %s", name, strings.Join(valid, ", "))
		}
	}
	selected := make([]*analysis.Analyzer, 0, len(all))
	for _, a := range all {
		if !slices.Contains(disable, a.Name) {
			selected = append(selected, a)
		}
	}
	return selected, nil
}
