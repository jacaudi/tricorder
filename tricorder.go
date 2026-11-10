package tricorder

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/analyzers/appendclone"
	"github.com/jacaudi/tricorder/analyzers/assertreuse"
	"github.com/jacaudi/tricorder/analyzers/benchloop"
	"github.com/jacaudi/tricorder/analyzers/blankimport"
	"github.com/jacaudi/tricorder/analyzers/blankvar"
	"github.com/jacaudi/tricorder/analyzers/boundarycopy"
	"github.com/jacaudi/tricorder/analyzers/buildererr"
	"github.com/jacaudi/tricorder/analyzers/canonmethod"
	"github.com/jacaudi/tricorder/analyzers/chainlen"
	"github.com/jacaudi/tricorder/analyzers/chandir"
	"github.com/jacaudi/tricorder/analyzers/clearloop"
	"github.com/jacaudi/tricorder/analyzers/cmddoc"
	"github.com/jacaudi/tricorder/analyzers/cmpor"
	"github.com/jacaudi/tricorder/analyzers/cobractx"
	"github.com/jacaudi/tricorder/analyzers/cobrahelp"
	"github.com/jacaudi/tricorder/analyzers/cobraout"
	"github.com/jacaudi/tricorder/analyzers/cobrarune"
	"github.com/jacaudi/tricorder/analyzers/cobravar"
	"github.com/jacaudi/tricorder/analyzers/constbytes"
	"github.com/jacaudi/tricorder/analyzers/ctorname"
	"github.com/jacaudi/tricorder/analyzers/ctxerr"
	"github.com/jacaudi/tricorder/analyzers/ctxname"
	"github.com/jacaudi/tricorder/analyzers/ctxtype"
	"github.com/jacaudi/tricorder/analyzers/deletefunc"
	"github.com/jacaudi/tricorder/analyzers/docphrase"
	"github.com/jacaudi/tricorder/analyzers/emptyslice"
	"github.com/jacaudi/tricorder/analyzers/enumgroup"
	"github.com/jacaudi/tricorder/analyzers/enumstringer"
	"github.com/jacaudi/tricorder/analyzers/enumtext"
	"github.com/jacaudi/tricorder/analyzers/errstrcmp"
	"github.com/jacaudi/tricorder/analyzers/errstring"
	"github.com/jacaudi/tricorder/analyzers/errunwrap"
	"github.com/jacaudi/tricorder/analyzers/examplefile"
	"github.com/jacaudi/tricorder/analyzers/fatalloop"
	"github.com/jacaudi/tricorder/analyzers/fieldcompare"
	"github.com/jacaudi/tricorder/analyzers/flagname"
	"github.com/jacaudi/tricorder/analyzers/getter"
	"github.com/jacaudi/tricorder/analyzers/gofatal"
	"github.com/jacaudi/tricorder/analyzers/golife"
	"github.com/jacaudi/tricorder/analyzers/gotwant"
	"github.com/jacaudi/tricorder/analyzers/httptimeout"
	"github.com/jacaudi/tricorder/analyzers/ifacename"
	"github.com/jacaudi/tricorder/analyzers/ifassign"
	"github.com/jacaudi/tricorder/analyzers/importalias"
	"github.com/jacaudi/tricorder/analyzers/inband"
	"github.com/jacaudi/tricorder/analyzers/initstyle"
	"github.com/jacaudi/tricorder/analyzers/integtag"
	"github.com/jacaudi/tricorder/analyzers/libloglevel"
	"github.com/jacaudi/tricorder/analyzers/libpanic"
	"github.com/jacaudi/tricorder/analyzers/linebreak"
	"github.com/jacaudi/tricorder/analyzers/lockdefer"
	"github.com/jacaudi/tricorder/analyzers/logandreturn"
	"github.com/jacaudi/tricorder/analyzers/mainexit"
	"github.com/jacaudi/tricorder/analyzers/minmaxloop"
	"github.com/jacaudi/tricorder/analyzers/mustcall"
	"github.com/jacaudi/tricorder/analyzers/mutexfield"
	"github.com/jacaudi/tricorder/analyzers/namecase"
	"github.com/jacaudi/tricorder/analyzers/namerepeat"
	"github.com/jacaudi/tricorder/analyzers/newval"
	"github.com/jacaudi/tricorder/analyzers/nocopy"
	"github.com/jacaudi/tricorder/analyzers/nogoinctor"
	"github.com/jacaudi/tricorder/analyzers/omitzeronum"
	"github.com/jacaudi/tricorder/analyzers/oncefunc"
	"github.com/jacaudi/tricorder/analyzers/optionstyle"
	"github.com/jacaudi/tricorder/analyzers/persistflag"
	"github.com/jacaudi/tricorder/analyzers/pkgdocfile"
	"github.com/jacaudi/tricorder/analyzers/printfname"
	"github.com/jacaudi/tricorder/analyzers/printfstyle"
	"github.com/jacaudi/tricorder/analyzers/ptrparam"
	"github.com/jacaudi/tricorder/analyzers/ptrstringer"
	"github.com/jacaudi/tricorder/analyzers/rawstring"
	"github.com/jacaudi/tricorder/analyzers/recvname"
	"github.com/jacaudi/tricorder/analyzers/refrecv"
	"github.com/jacaudi/tricorder/analyzers/resultname"
	"github.com/jacaudi/tricorder/analyzers/reverseloop"
	"github.com/jacaudi/tricorder/analyzers/secretfield"
	"github.com/jacaudi/tricorder/analyzers/sigchan"
	"github.com/jacaudi/tricorder/analyzers/sliceindex"
	"github.com/jacaudi/tricorder/analyzers/sortedkeys"
	"github.com/jacaudi/tricorder/analyzers/sprintfbytes"
	"github.com/jacaudi/tricorder/analyzers/srvtimeout"
	"github.com/jacaudi/tricorder/analyzers/strenum"
	"github.com/jacaudi/tricorder/analyzers/strenumcodec"
	"github.com/jacaudi/tricorder/analyzers/subtestname"
	"github.com/jacaudi/tricorder/analyzers/tablerow"
	"github.com/jacaudi/tricorder/analyzers/testdouble"
	"github.com/jacaudi/tricorder/analyzers/testifymix"
	"github.com/jacaudi/tricorder/analyzers/testpanic"
	"github.com/jacaudi/tricorder/analyzers/testrelpath"
	"github.com/jacaudi/tricorder/analyzers/timeunit"
	"github.com/jacaudi/tricorder/analyzers/tlsfloor"
	"github.com/jacaudi/tricorder/analyzers/typealias"
	"github.com/jacaudi/tricorder/analyzers/typednilerr"
	"github.com/jacaudi/tricorder/analyzers/versionvars"
	"github.com/jacaudi/tricorder/analyzers/xtestfunc"
	"github.com/jacaudi/tricorder/analyzers/yodaconst"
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
