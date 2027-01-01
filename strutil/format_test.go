package strutil_test

import (
	"strings"
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestUpperOrLowerCase(t *testing.T) {
	// Title
	assert.Eq(t, "HI WELCOME", strutil.Title("hi welcome"))

	// Uppercase, Lowercase
	assert.Eq(t, "ABC", strutil.Upper("abc"))
	assert.Eq(t, "ABC", strutil.Uppercase("abc"))
	assert.Eq(t, "abc", strutil.Lower("ABC"))
	assert.Eq(t, "abc", strutil.Lowercase("ABC"))
}

func TestUpperFirst(t *testing.T) {
	tests := []struct {
		give string
		want string
	}{
		{"a", "A"},
		{"", ""},
		{"ab", "Ab"},
		{"Ab", "Ab"},
		{"привет", "Привет"},
		{"école", "École"},
		{"κόσμος", "Κόσμος"},
		{"élAn", "ÉlAn"},
		{"ǅungla", "Ǆungla"},
		{"中文 support", "中文 support"},
		{"support 中文", "Support 中文"},
	}
	for _, tt := range tests {
		assert.Eq(t, tt.want, strutil.UpFirst(tt.give))
		assert.Eq(t, tt.want, strutil.UpperFirst(tt.give))
	}
}

func TestLowerFirst(t *testing.T) {
	tests := []struct {
		give string
		want string
	}{
		{"A", "a"},
		{"", ""},
		{"Ab", "ab"},
		{"ab", "ab"},
		{"Привет", "привет"},
		{"École", "école"},
		{"Κόσμος", "κόσμος"},
		{"ÉlAn", "élAn"},
		{"ǅungla", "ǆungla"},
		{"中文 support", "中文 support"},
		{"Support 中文", "support 中文"},
	}

	for _, tt := range tests {
		assert.Eq(t, tt.want, strutil.LoFirst(tt.give))
		assert.Eq(t, tt.want, strutil.LowerFirst(tt.give))
	}
}

func TestUpperWord(t *testing.T) {
	tests := []struct {
		give string
		want string
	}{
		{"a", "A"},
		{"", ""},
		{"ab", "Ab"},
		{"Ab", "Ab"},
		{"hi lo", "Hi Lo"},
		{"hi lo wr", "Hi Lo Wr"},
		{"!Test it!", "!Test It!"},
		{"This is a Test.", "This Is A Test."},
		{"TTtest TThis...good at This", "TTtest TThis...Good At This"},
		{"test...test...this...is..WOrk", "Test...Test...This...Is..WOrk"},
		{"试一试中文", "试一试中文"},
		{"中文也可以upper word", "中文也可以Upper Word"},
		{"文", "文"},
		{"wo...shi...中文", "Wo...Shi...中文"},
		{"...", "..."},
	}

	for _, tt := range tests {
		assert.Eq(t, tt.want, strutil.UpperWord(tt.give))
	}
	assert.Eq(t, "Hi Lo", strutil.UpWords("hi lo"))

	// non-ASCII letters are part of a word
	assert.Eq(t, "Héllo Wörld", strutil.UpperWord("héllo wörld"))
	assert.Eq(t, "Élan Vital", strutil.UpperWord("élan vital"))
	assert.Eq(t, "Привет Мир", strutil.UpperWord("привет мир"))
	assert.Eq(t, "Cafe\u0301s", strutil.UpperWord("cafe\u0301s"))
	// letters without case still separate words
	assert.Eq(t, "中文Abc", strutil.UpperWord("中文abc"))
}

func TestSnakeCase(t *testing.T) {
	is := assert.New(t)
	tests := map[string]string{
		"RangePrice":  "range_price",
		"rangePrice":  "range_price",
		"range_price": "range_price",
		"中文Snake":     "中文_snake",
		"UserID":      "user_id",
		"HTTPServer":  "http_server",
		// known acronyms stay in one word before a plural "s" or a version
		"IDs":         "ids",
		"IDsList":     "ids_list",
		"APIs":        "apis",
		"URLs":        "urls",
		"IPv4Address": "ipv4_address",
		"IPv6Addr":    "ipv6_addr",
		"UUIDv4":      "uuidv4",
		"ID":          "id",
		// other capitals still split
		"HTTPS":     "https",
		"IDCard":    "id_card",
		"IPAddress": "ip_address",
		"JSONData":  "json_data",
	}

	for sample, want := range tests {
		is.Eq(want, strutil.SnakeCase(sample))
	}

	is.Eq("range-price", strutil.Snake("rangePrice", "-"))
	is.Eq("range price", strutil.SnakeCase("rangePrice", " "))
}

func TestSnakeCaseSeparator(t *testing.T) {
	for _, tt := range []struct {
		input, sep, want string
	}{
		{"User::Name", "::", "user::name"},
		{"-userName", "->", "-user->name"},
		{"::::UserName", "::", "user::name"},
		{"中文·→Name", "·→", "中文·→name"},
		{"__UserID", "_", "user_id"},
		{"UserID", "", "userid"},
	} {
		t.Run(tt.input, func(t *testing.T) {
			assert.Eq(t, tt.want, strutil.SnakeCase(tt.input, tt.sep))
		})
	}
}

func TestCamelCase(t *testing.T) {
	is := assert.New(t)
	tests := map[string]string{
		"rangePrice":     "rangePrice",
		"range_price":    "rangePrice",
		"_range_price":   "RangePrice",
		"try中文":          "try中文",
		"_try中文":         "Try中文",
		"中文try":          "中文try",
		"中文_try":         "中文Try",
		"range__price":   "rangePrice",
		"range_1_price_": "range_1Price_",
		"range_Price":    "rangePrice",
	}

	for sample, want := range tests {
		is.Eq(want, strutil.CamelCase(sample))
	}

	is.Eq("rangePrice", strutil.Camel("range-price", "-"))
	is.Eq("rangePrice", strutil.CamelCase("range price", " "))
	is.Eq("中文Try", strutil.CamelCase("中文 try", " "))

	// custom sep char
	is.Eq("rangePrice", strutil.CamelCase("range+price", "+"))
	is.Eq("rangePrice", strutil.CamelCase("range*price", "*"))
}

func TestIndent(t *testing.T) {
	is := assert.New(t)

	is.Eq("", strutil.Indent("", ".."))
	is.Eq("\n", strutil.Indent("\n", ".."))
	is.Eq("..abc\n..def", strutil.Indent("abc\ndef", ".."))
}

func TestReplaces(t *testing.T) {
	str := "{name} age is {age}"
	assert.Eq(t, "tom age is 20", strutil.Replaces(str, map[string]string{
		"{name}": "tom",
		"{age}":  "20",
	}))

	// ReplaceVars
	assert.Eq(t, "no var string", strutil.ReplaceVars("no var string", nil))
	assert.Eq(t, "tom age is 20", strutil.ReplaceVars(str, map[string]string{
		"name": "tom",
		"age":  "20",
	}))
}

func TestReplaces_overlappingKeys(t *testing.T) {
	pairs := map[string]string{"user": "U", "username": "N", "": "-"}
	// the map order is random, so check it more than once
	for i := 0; i < 50; i++ {
		assert.Eq(t, "U N", strutil.Replaces("user username", map[string]string{"user": "U", "username": "N"}))
		assert.Eq(t, "N-", strutil.Replaces("username", pairs))
	}
}

func TestNewReplacerEmptyKey(t *testing.T) {
	pairs := map[string]string{"": ":"}
	replacer := strutil.NewReplacer(pairs)
	standard := strings.NewReplacer("", ":")
	for _, input := range []string{"", "ab", "é中文"} {
		t.Run(input, func(t *testing.T) {
			want := standard.Replace(input)
			assert.Eq(t, want, replacer.Replace(input))
			assert.Eq(t, want, strutil.Replaces(input, pairs))
		})
	}
}
