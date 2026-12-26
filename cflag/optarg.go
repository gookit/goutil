package cflag

import (
	"github.com/gookit/goutil/errorx"
	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/strutil"
)

// OptCheckFn define
type OptCheckFn func(val any) error

// FlagOpt struct
type FlagOpt struct {
	// Shortcuts short names. eg: ["o", "a"]
	Shortcuts []string
	// Required option
	Required bool
	// Validator for check option value
	Validator OptCheckFn
}

// HelpName string
func (o *FlagOpt) HelpName(name string) string {
	return AddPrefixes(name, o.Shortcuts)
}

// FlagArg struct
type FlagArg struct {
	// Value for the flag argument
	*structs.Value
	// default value
	defVal any
	// default value string, use of help
	defStr string
	// Name of the argument
	Name string
	// Desc arg description
	Desc string
	// Index of the argument
	Index int
	// Required argument
	Required bool
	// Arrayed argument. MUST on the last
	Arrayed bool // support arrayed argument
	// Validator for check input value. It is called for each value of an arrayed argument.
	Validator func(val string) error
}

// NewArg create instance
func NewArg(name, desc string, required bool) *FlagArg {
	return &FlagArg{Name: name, Desc: desc, Required: required}
}

// check arg config and init
func (a *FlagArg) check() error {
	if a.Name == "" {
		return errorx.Rawf("cflag: arg#%d name cannot be empty", a.Index)
	}

	// Value is not set on args from NewArg() or a struct literal
	if a.Value == nil {
		a.Value = structs.NewValue(nil)
	}
	if a.Required && a.V != nil {
		return errorx.Rawf("cflag: cannot set default value for 'required' arg: %s", a.Name)
	}

	if a.Desc == "" {
		a.Desc = "no description"
	}

	a.defVal = a.V
	a.defStr = a.String()
	return nil
}

// validate an input value by the custom validator
func (a *FlagArg) validate(pos int, val string) error {
	if a.Validator == nil {
		return nil
	}

	if err := a.Validator(val); err != nil {
		return errorx.Rawf("argument '%s'(#%d): %s", a.Name, pos, err.Error())
	}
	return nil
}

// HelpDesc string build
func (a *FlagArg) HelpDesc() string {
	desc := strutil.UpperFirst(a.Desc)
	if a.Required {
		desc = "<red>*</>" + desc
	}

	if a.defStr != "" {
		desc += "(default: <mga>" + a.defStr + "</>)"
	}
	return desc
}
