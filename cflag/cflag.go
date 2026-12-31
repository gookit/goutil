// Package cflag Wraps and extends go `flag.FlagSet` to build simple command line applications
//
//   - Support auto render a pretty help panel
//   - Allow to add shortcuts for flag option
//   - Allow binding named arguments
//   - Allow set required for argument or option
//   - Allow set validator for argument or option
package cflag

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/gookit/goutil/errorx"
	"github.com/gookit/goutil/internal/comfunc"
	"github.com/gookit/goutil/mathutil"
	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/basefn"
	"github.com/gookit/goutil/x/ccolor"
	"github.com/gookit/goutil/x/stdio"
)

// CFlags wrap and extends the go flag.FlagSet
//
// eg:
//
//	// Can be set required and shorts on desc:
//	// format1: desc;required
//	cmd.IntVar(&age, "age", 0, "your age;true")
//	// format2: desc;required;shorts
//	cmd.IntVar(&age, "age", 0, "your age;true;a")
//	// format3: desc{[required;shorts]} - the desc may contain ';'
//	cmd.IntVar(&age, "age", 0, "your age; in years{[true;a]}")
type CFlags struct {
	*flag.FlagSet
	prepared bool
	// bound options.
	bindOpts map[string]*FlagOpt
	// shortcuts map for options. eg: n -> name
	shortcuts map[string]string

	// argWidth max width value
	argWidth int
	// bound arguments.
	bindArgs []*FlagArg
	// the argument name to index map.
	argNames map[string]int
	// remainArgs after binding args
	remainArgs []string

	// Desc command description
	Desc  string
	Usage string // command usage contents
	// Version command version number
	Version string
	// Example command usage examples
	Example string
	// LongHelp custom help
	LongHelp string
	// HelpOnEmptyArgs show help when not input args. default: false
	HelpOnEmptyArgs bool
	// HelpFunc custom help render func
	HelpFunc func(c *CFlags)

	// AfterFlagParse handler. return false to stop continue run Func.
	//  - fire on flag options parsed, before binding arguments
	AfterFlagParse func(c *CFlags) bool
	// BeforeRun handler for the command. return false to stop run Func.
	//
	// TIP: You can do some processing or intercept command execution before running.
	BeforeRun func(c *CFlags) bool
	// Func handler for the command
	Func func(c *CFlags) error
}

// New create new instance.
//
// Usage:
//
//	cmd := cflag.New(func(c *cflag.CFlags) {
//		c.Version = "0.1.2"
//		c.Desc = "this is my cli tool"
//	})
//
//	// binding opts and args
//
//	cmd.Parse(nil)
func New(fns ...func(c *CFlags)) *CFlags {
	return NewEmpty(func(c *CFlags) {
		c.FlagSet = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	}).WithConfigFn(fns...)
}

// NewWith create new instance.
//
// Usage:
//
//	cmd := cflag.NewWith("0.1.2", "this is my cli tool")
//
//	// binding opts and args
//
//	cmd.Parse(nil)
func NewWith(name, version, desc string, fns ...func(c *CFlags)) *CFlags {
	return NewEmpty(func(c *CFlags) {
		c.Desc = desc
		c.Version = version
		c.FlagSet = flag.NewFlagSet(name, flag.ContinueOnError)
	}).WithConfigFn(fns...)
}

// NewEmpty instance.
func NewEmpty(fns ...func(c *CFlags)) *CFlags {
	c := &CFlags{
		argWidth:  12,
		shortcuts: make(map[string]string),
		bindOpts:  make(map[string]*FlagOpt),
		argNames:  make(map[string]int, 4),
	}

	return c.WithConfigFn(fns...)
}

/*************************************************************
 * config command flags
 *************************************************************/

// WithDesc for command
func WithDesc(desc string) func(c *CFlags) {
	return func(c *CFlags) { c.Desc = desc }
}

// WithVersion for command
func WithVersion(version string) func(c *CFlags) {
	return func(c *CFlags) { c.Version = version }
}

// WithConfigFn for command
func (c *CFlags) WithConfigFn(fns ...func(c *CFlags)) *CFlags {
	for _, fn := range fns {
		fn(c)
	}
	return c
}

// AddValidator for a flag option
func (c *CFlags) AddValidator(name string, fn OptCheckFn) {
	c.ConfigOpt(name, func(opt *FlagOpt) {
		opt.Validator = fn
	})
}

// ConfigOpt for a flag option
func (c *CFlags) ConfigOpt(name string, fn func(opt *FlagOpt)) {
	if c.Lookup(name) == nil {
		basefn.Panicf("cflag: option '%s' is not registered", name)
	}

	// init on not exist
	if _, ok := c.bindOpts[name]; !ok {
		c.bindOpts[name] = &FlagOpt{}
	}

	fn(c.bindOpts[name])
}

// AddShortcuts for option flag
func (c *CFlags) AddShortcuts(name string, shorts ...string) {
	c.addShortcuts(name, shorts)
	c.ConfigOpt(name, func(opt *FlagOpt) {
		opt.Shortcuts = append(opt.Shortcuts, shorts...)
	})
}

// addShortcuts for option flag
func (c *CFlags) addShortcuts(name string, shorts []string) {
	for _, short := range shorts {
		if regName, ok := c.shortcuts[short]; ok {
			basefn.Panicf("cflag: shortcut '%s' has been used by option '%s'", short, regName)
		}

		c.shortcuts[short] = name
	}
}

// AddArg binding for command, by position
//
//	c.AddArg("name", "desc ...")
//	c.AddArg("name", "desc ...", required: bool)
//	c.AddArg("name", "desc ...", required: bool, default: any)
//	c.AddArg("name", "desc ...", required: bool, default: any, isArray: bool)
func (c *CFlags) AddArg(name, desc string, requireDefaultArrayed ...any) {
	var required, isArray bool
	var defValue any
	if ln := len(requireDefaultArrayed); ln > 0 {
		bVal, err := comfunc.ToBool(requireDefaultArrayed[0])
		if err == nil {
			required = bVal
		}
		if ln > 1 { // 2th set default value
			defValue = requireDefaultArrayed[1]
		}
		if ln > 2 { // 3th set isArrayed
			if bVal, ok := requireDefaultArrayed[2].(bool); ok {
				isArray = bVal
			}
		}
	}

	arg := &FlagArg{
		Name:  name,
		Desc:  desc,
		Value: structs.NewValue(defValue),
		// required
		Required: required,
		Arrayed:  isArray,
	}

	c.BindArg(arg)
}

// BindArg for command
func (c *CFlags) BindArg(arg *FlagArg) {
	arg.Index = len(c.bindArgs)

	// check arg info
	basefn.PanicErr(arg.check())

	if _, ok := c.argNames[arg.Name]; ok {
		basefn.Panicf("cflag: arg '%s' have been registered", arg.Name)
	}

	// register
	c.bindArgs = append(c.bindArgs, arg)
	c.argWidth = mathutil.MaxInt(c.argWidth, len(arg.Name))
	c.argNames[arg.Name] = arg.Index
}

/*************************************************************
 * parse command flags
 *************************************************************/

// QuickRun parse OS flags and run command, will auto handle error
func (c *CFlags) QuickRun() { c.MustParse(nil) }

// MustRun parse flags and run command. alias of MustParse()
func (c *CFlags) MustRun(args []string) { c.MustParse(args) }

// MustParse parse flags and run command, will auto handle error
func (c *CFlags) MustParse(args []string) {
	if err := c.Parse(args); err != nil {
		ccolor.Redln("ERROR:", err)
	}
}

// ErrStopRun error
var ErrStopRun = errors.New("stop run")

// Parse flags and run command func.
//
// If args is nil, will parse os.Args
//
//   - will auto handle display help on with --help, -h
func (c *CFlags) Parse(args []string) error {
	if args == nil {
		args = os.Args[1:]
	}

	defer func() {
		if err := recover(); err != nil {
			ccolor.Errorln("ERROR:", err)
			if Debug {
				fmt.Println(errorx.Newf("(debug mode)RECOVERD PARSE ERROR: %v", err))
			}
		}
	}()

	// prepare
	if err := c.Prepare(); err != nil {
		return err
	}

	// show help when no args
	if c.HelpOnEmptyArgs && len(args) == 0 {
		c.showHelp(nil)
		return nil
	}

	// do parsing(will handle show help)
	if err := c.DoParse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			c.showHelp(nil)
			return nil // ignore help error
		}
		if errors.Is(err, ErrStopRun) {
			return nil
		}
		return err
	}

	// call before run
	if c.BeforeRun != nil && !c.BeforeRun(c) {
		return nil
	}

	// call func
	if c.Func != nil {
		return c.Func(c)
	}
	return nil
}

// Prepare for parse. (internal use)
func (c *CFlags) Prepare() error {
	if c.prepared {
		return nil
	}
	c.prepared = true

	// dont use flag output.
	// c.SetOutput(io.Discard)

	// parse flag usage string
	c.VisitAll(func(f *flag.Flag) {
		if regName, ok := c.shortcuts[f.Name]; ok {
			basefn.Panicf("cflag: name '%s' has been as shortcut by '%s'", f.Name, regName)
		}

		f.Usage = c.parseFlagUsage(f.Name, f.Usage)
	})

	// custom something
	// c.FlagSet.Usage = c.ShowHelp
	c.FlagSet.Usage = func() {}
	return nil
}

// do parse flag.Usage string.
func (c *CFlags) parseFlagUsage(name, usage string) string {
	opt, ok := c.bindOpts[name]
	if !ok {
		c.bindOpts[name] = &FlagOpt{}
		opt = c.bindOpts[name]
	}

	desc := strings.Trim(usage, "; ")

	// FORMAT: desc{[required;shorts]}. The definition is wrapped explicitly,
	// so a ';' in the desc text stays part of the desc.
	if strings.HasSuffix(desc, "]}") {
		if i := strings.LastIndex(desc, "{["); i >= 0 {
			parts := strutil.SplitNTrimmed(desc[i+2:len(desc)-2], ";", 2)
			return c.applyUsageMeta(name, opt, strings.TrimSpace(desc[:i]), parts)
		}
	}

	if !strings.ContainsRune(desc, ';') {
		return strutil.UpperFirst(desc)
	}

	// FORMAT: desc;required;shorts
	parts := strutil.SplitNTrimmed(desc, ";", 3)
	return c.applyUsageMeta(name, opt, parts[0], parts[1:])
}

// applyUsageMeta applies the definition parts [required, shorts] of a flag
// usage to opt and returns the display desc.
func (c *CFlags) applyUsageMeta(name string, opt *FlagOpt, desc string, meta []string) string {
	desc = strutil.UpperFirst(desc)
	// required
	if len(meta) > 0 {
		if bl, err := strutil.Bool(meta[0]); err == nil && bl {
			desc = "<red>*</>" + desc
			opt.Required = true
		}
	}

	// shortcuts
	if len(meta) > 1 && len(meta[1]) > 0 {
		opt.Shortcuts = SplitShortcut(meta[1])
		c.addShortcuts(name, opt.Shortcuts)
	}
	return desc
}

// DoParse parse options and validate, collect args. (internal use)
func (c *CFlags) DoParse(args []string) error {
	return c.doParse(args, true)
}

// DoParseStopOnArg parse options and stop at first argument.
func (c *CFlags) DoParseStopOnArg(args []string) error {
	return c.doParse(args, false)
}

func (c *CFlags) doParse(args []string, interspersed bool) error {
	if len(c.shortcuts) > 0 && len(args) > 0 {
		if interspersed {
			args = ReplaceShorts(args, c.shortcuts)
		} else {
			args = ReplaceShorts(args, c.shortcuts, c.stopOnFirstArg)
		}
	}
	if interspersed && len(args) > 0 {
		args = c.interspersedArgs(args)
	}

	// do parsing
	if err := c.FlagSet.Parse(args); err != nil {
		return err
	}

	// check option values
	if err := c.checkBindOpts(); err != nil {
		return err
	}

	// fire hook: after flag parse
	if c.AfterFlagParse != nil && !c.AfterFlagParse(c) {
		return ErrStopRun
	}

	return c.bindParsedArgs()
}

func (c *CFlags) stopOnFirstArg(arg string) (bool, bool) {
	fg, hasValue := c.lookupArgFlag(arg)
	if fg == nil {
		return arg == "" || arg[0] != '-', false
	}
	return false, !hasValue && !isBoolFlag(fg)
}

func (c *CFlags) interspersedArgs(args []string) []string {
	opts := make([]string, 0, len(args))
	rest := make([]string, 0, len(args))
	seenArg := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == ParseStopMark {
			rest = append(rest, args[i+1:]...)
			break
		}

		fg, hasValue := c.lookupArgFlag(arg)
		if fg == nil {
			if seenArg {
				rest = append(rest, arg)
			} else {
				if arg == "" || arg[0] != '-' || strutil.IsNumeric(arg) {
					seenArg = true
					rest = append(rest, arg)
				} else {
					opts = append(opts, arg)
				}
			}
			continue
		}

		opts = append(opts, arg)
		if !hasValue && !isBoolFlag(fg) && i+1 < len(args) {
			i++
			opts = append(opts, args[i])
		}
	}

	if len(rest) > 0 {
		opts = append(opts, ParseStopMark)
	}
	return append(opts, rest...)
}

func (c *CFlags) lookupArgFlag(arg string) (*flag.Flag, bool) {
	if arg == "" || arg == "-" || arg[0] != '-' {
		return nil, false
	}

	name := strings.TrimLeft(arg, "-")
	if name == "" {
		return nil, false
	}

	hasValue := false
	if idx := strings.IndexByte(name, '='); idx >= 0 {
		name = name[:idx]
		hasValue = true
	}

	if c.Lookup(name) == nil {
		if fullName, ok := c.shortcuts[name]; ok {
			name = fullName
		}
	}
	return c.Lookup(name), hasValue
}

type boolFlag interface {
	IsBoolFlag() bool
}

func isBoolFlag(fg *flag.Flag) bool {
	bf, ok := fg.Value.(boolFlag)
	return ok && bf.IsBoolFlag()
}

// isMissingOpt reports whether a required option has no value. The text of an
// unset value is only empty for string-like types, an int gives "0" for example.
func isMissingOpt(fg *flag.Flag, given bool) bool {
	if !given {
		isZero, _ := IsZeroValue(fg, fg.Value.String())
		return isZero
	}

	// a func value has no text, so being given is enough
	return fg.Value.String() == "" && reflect.TypeOf(fg.Value).Kind() != reflect.Func
}

// check bind option flags
func (c *CFlags) checkBindOpts() error {
	given := make(map[string]bool)
	c.Visit(func(fg *flag.Flag) { given[fg.Name] = true })

	for name, opt := range c.bindOpts {
		fg := c.Lookup(name)
		fv := fg.Value
		if opt.Required && isMissingOpt(fg, given[name]) {
			return errorx.Rawf("flag option '%s' is required", name)
		}

		if opt.Validator == nil {
			continue
		}

		// call validator
		if fg, ok := fv.(flag.Getter); ok {
			err := opt.Validator(fg.Get())
			if err != nil {
				return errorx.Rawf("flag option '%s': %s", name, err.Error())
			}
		}
	}
	return nil
}

// desc for command
func (c *CFlags) bindParsedArgs() error {
	args := c.Args()
	argN := len(args) - 1 // max index

	// fix: need reset value to default, on repeat parse
	for _, arg := range c.bindArgs {
		arg.V = arg.defVal
	}

	var lastIdx int
	for _, arg := range c.bindArgs {
		name := arg.Name
		if arg.Index > argN {
			if arg.Required {
				return errorx.Rawf("argument '%s'(#%d) is required", name, arg.Index)
			}
			break
		}

		lastIdx++
		val := args[arg.Index]
		if arg.Required && val == "" {
			return errorx.Rawf("argument '%s'(#%d) is required", name, arg.Index)
		}

		if arg.Arrayed {
			vals := args[arg.Index:]
			for i, v := range vals {
				if err := arg.validate(arg.Index+i, v); err != nil {
					return err
				}
			}

			arg.V = vals
			args = nil // clean it
			break
		}

		if err := arg.validate(arg.Index, val); err != nil {
			return err
		}
		arg.V = val
	}

	// collect remain args
	if lastIdx <= argN && len(args) > 0 {
		c.remainArgs = args[lastIdx:]
	} else if lastIdx == 0 {
		c.remainArgs = args // all args
	} else {
		c.remainArgs = nil
	}
	return nil
}

// Arg get by bind name
//
//	val := c.Arg("name").String()
func (c *CFlags) Arg(name string) *FlagArg {
	idx, ok := c.argNames[name]
	if !ok {
		basefn.Panicf("cflag: get not binding arg '%s'", name)
	}
	return c.bindArgs[idx]
}

// RemainArgs get
func (c *CFlags) RemainArgs() []string { return c.remainArgs }

// Name for command
func (c *CFlags) Name() string { return filepath.Base(c.FlagSet.Name()) }

// BinFile path for command
func (c *CFlags) BinFile() string { return c.FlagSet.Name() }

/*************************************************************
 * render command help
 *************************************************************/

// desc for command
func (c *CFlags) helpDesc() string {
	desc := strutil.UpperFirst(c.Desc)

	if c.Version != "" {
		if strings.HasPrefix(c.Version, "v") {
			desc += "(v" + c.Version[1:] + ")"
		} else {
			desc += "(v" + c.Version + ")"
		}
	}
	return desc
}

// ShowHelp for command
func (c *CFlags) ShowHelp() { c.showHelp(nil) }

// show help for command
func (c *CFlags) showHelp(err error) {
	if c.HelpFunc != nil {
		c.HelpFunc(c)
		return
	}

	binName := c.Name()
	helpVars := map[string]string{
		"{{cmd}}":     binName,
		"{{command}}": binName,
		"{{binName}}": binName,
		"{{binFile}}": c.BinFile(),
	}

	buf := new(strutil.Buffer)
	if err != nil {
		buf.Printf("<error>ERROR:</> %s\n", err.Error())
	} else {
		buf.Printf("<cyan>%s</>\n\n", c.helpDesc())
	}

	if c.Usage != "" {
		buf.Printf("<comment>Usage:</> %s\n", c.Usage)
	} else {
		buf.Printf("<comment>Usage:</> %s [--Options...] [...Arguments]\n", binName)
	}
	buf.WriteStr("<comment>Options:</>\n")

	// render options help
	c.RenderOptionsHelp(buf)
	buf.WriteStr1Nl("  <green>--help, -h</>" + strings.Repeat("    ", 4) + "Display command help")

	if len(c.bindArgs) > 0 {
		buf.WriteStr1("\n<comment>Arguments:</>\n")
		for _, arg := range c.bindArgs {
			buf.Printf(
				"  <green>%s</>   %s\n",
				strutil.PadRight(arg.Name, " ", c.argWidth),
				arg.HelpDesc(),
			)
		}
	}

	if c.LongHelp != "" {
		buf.WriteStr1Nl("\n<comment>Help:</>")
		buf.WriteStr1Nl(strings.Trim(c.LongHelp, "\n"))
	}

	if c.Example != "" {
		buf.WriteStr1Nl("\n<comment>Examples:</>")
		buf.WriteStr1(strings.Trim(c.Example, "\n"))
	}

	ccolor.Fprintln(c.Output(), strutil.Replaces(buf.String(), helpVars))
}

var optionIndentSpace = "\n" + strings.Repeat("    ", 7)

// RenderOptionsHelp prints, to standard error unless configured otherwise, the
// default values of all defined command-line flags in the set. See the
// documentation for the global function PrintDefaults for more information.
//
// from flag.PrintDefaults
func (c *CFlags) RenderOptionsHelp(buf *strutil.Buffer) {
	c.VisitAll(func(opt *flag.Flag) {
		var b strings.Builder
		b.Grow(64)

		mate := c.bindOpts[opt.Name]
		stdio.Fprintf(&b, "  <info>%s</>", mate.HelpName(opt.Name))

		typName, usage := flag.UnquoteUsage(opt)
		if len(typName) > 0 {
			b.WriteString(" ")
			b.WriteString(typName)
		}

		// Boolean flags of one ASCII letter are so common we
		// treat them specially, putting their usage on the same line.
		lnDiff := b.Len() - 9 - 24 // -9: <info></>
		if lnDiff < 0 {
			b.WriteString("    ")
			b.WriteString(strings.Repeat(" ", -lnDiff))
		} else {
			// Four spaces before the tab triggers good alignment
			// for both 4- and 8-space tab stops.
			b.WriteString(optionIndentSpace)
		}
		b.WriteString(strings.ReplaceAll(usage, "\n", optionIndentSpace))

		// put quotes on the string value
		if isZero, isStr := IsZeroValue(opt, opt.DefValue); !isZero {
			if isStr {
				stdio.Fprintf(&b, " (default <magentaB>%q</>)", opt.DefValue)
			} else {
				stdio.Fprintf(&b, " (default <magentaB>%v</>)", opt.DefValue)
			}
		}

		// arrayed, repeatable
		if _, ok := opt.Value.(RepeatableFlag); ok {
			b.WriteString(" <cyan>(repeatable)</>")
		}

		b.WriteByte('\n')
		buf.WriteStr1(b.String())
	})
}
