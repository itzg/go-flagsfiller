package flagsfiller_test

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/iancoleman/strcase"
	"github.com/itzg/go-flagsfiller"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStringFields(t *testing.T) {
	type Config struct {
		Host          string
		MultiWordName string
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{"--host", "h1", "--multi-word-name", "val1"})
	require.NoError(t, err)

	assert.Equal(t, "h1", config.Host)
	assert.Equal(t, "val1", config.MultiWordName)
}

func TestCustomFields(t *testing.T) {
	type CustomStringType string
	type CustomBoolType bool
	type CustomFloat64 float64
	type CustomDuration time.Duration
	type CustomInt64 int64
	type CustomInt int
	type CustomUint64 uint64
	type CustomUint uint
	type CustomStringSlice []string
	type CustomStringMap map[string]string

	t.Run("Default values", func(t *testing.T) {
		type Config struct {
			String              CustomStringType   `default:"stringValue"`
			Bool                CustomBoolType     `default:"true"`
			Float64             CustomFloat64      `default:"1.234"`
			Duration            CustomDuration     `type:"duration" default:"2s"`
			Int64               CustomInt64        `default:"-1"`
			Int                 CustomInt          `default:"-2"`
			Uint64              CustomUint64       `default:"1"`
			Uint                CustomUint         `default:"2"`
			StringSlice         CustomStringSlice  `type:"stringSlice" default:"one,two"`
			SliceOfCustomString []CustomStringType `default:"one,two"`
			StringMap           CustomStringMap    `type:"stringMap" default:"one=value1,two=value2"`
		}

		var config Config

		filler := flagsfiller.New()

		var flagset flag.FlagSet
		err := filler.Fill(&flagset, &config)
		require.NoError(t, err)

		err = flagset.Parse([]string{})
		require.NoError(t, err)

		assert.Equal(t, CustomStringType("stringValue"), config.String)
		assert.Equal(t, CustomBoolType(true), config.Bool)
		assert.Equal(t, CustomFloat64(1.234), config.Float64)
		assert.Equal(t, CustomDuration(2*time.Second), config.Duration)
		assert.Equal(t, CustomInt64(-1), config.Int64)
		assert.Equal(t, CustomInt(-2), config.Int)
		assert.Equal(t, CustomUint64(1), config.Uint64)
		assert.Equal(t, CustomUint(2), config.Uint)
		assert.Equal(t, CustomStringSlice{"one", "two"}, config.StringSlice)
		assert.Equal(t, []CustomStringType{"one", "two"}, config.SliceOfCustomString)
		assert.Equal(t, CustomStringMap{"one": "value1", "two": "value2"}, config.StringMap)
	})

	t.Run("Values set from arguments", func(t *testing.T) {
		type Config struct {
			String              CustomStringType
			Bool                CustomBoolType
			Float64             CustomFloat64
			Duration            CustomDuration `type:"duration"`
			Int64               CustomInt64
			Int                 CustomInt
			Uint64              CustomUint64
			Uint                CustomUint
			StringSlice         CustomStringSlice `type:"stringSlice"`
			SliceOfCustomString []CustomStringType
			StringMap           CustomStringMap `type:"stringMap"`
		}

		var config Config

		filler := flagsfiller.New()

		var flagset flag.FlagSet
		err := filler.Fill(&flagset, &config)
		require.NoError(t, err)

		err = flagset.Parse([]string{
			"--string", "stringValue",
			"--bool", "true",
			"--float-64", "1.234",
			"--duration", "2s",
			"--int-64", "-1",
			"--int", "-2",
			"--uint-64", "1",
			"--uint", "2",
			"--string-slice", "one,two",
			"--slice-of-custom-string", "one,two",
			"--string-map", "one=value1,two=value2",
		})
		require.NoError(t, err)

		assert.Equal(t, CustomStringType("stringValue"), config.String)
		assert.Equal(t, CustomBoolType(true), config.Bool)
		assert.Equal(t, CustomFloat64(1.234), config.Float64)
		assert.Equal(t, CustomDuration(2*time.Second), config.Duration)
		assert.Equal(t, CustomInt64(-1), config.Int64)
		assert.Equal(t, CustomInt(-2), config.Int)
		assert.Equal(t, CustomUint64(1), config.Uint64)
		assert.Equal(t, CustomUint(2), config.Uint)
		assert.Equal(t, CustomStringSlice{"one", "two"}, config.StringSlice)
		assert.Equal(t, []CustomStringType{"one", "two"}, config.SliceOfCustomString)
		assert.Equal(t, CustomStringMap{"one": "value1", "two": "value2"}, config.StringMap)
	})

	t.Run("test usage", func(t *testing.T) {
		type Config struct {
			String              CustomStringType   `default:"stringValue"`
			Bool                CustomBoolType     `default:"true"`
			Float64             CustomFloat64      `default:"1.234"`
			Duration            CustomDuration     `type:"duration" default:"2s"`
			Int64               CustomInt64        `default:"-1"`
			Int                 CustomInt          `default:"-2"`
			Uint64              CustomUint64       `default:"1"`
			Uint                CustomUint         `default:"2"`
			StringSlice         CustomStringSlice  `type:"stringSlice" default:"one,two"`
			SliceOfCustomString []CustomStringType `default:"one,two"`
			StringMap           CustomStringMap    `type:"stringMap" default:"one=value1,two=value2"`
		}

		var config Config

		filler := flagsfiller.New()

		var flagset flag.FlagSet
		err := filler.Fill(&flagset, &config)
		require.NoError(t, err)

		buf := grabUsage(&flagset)
		assert.Equal(t, `
  -bool value
    	 (default true)
  -duration value
    	 (default 2s)
  -float-64 value
    	 (default 1.234)
  -int value
    	 (default -2)
  -int-64 value
    	 (default -1)
  -slice-of-custom-string value
    	 (default one,two)
  -string value
    	 (default stringValue)
  -string-map value
    	 (default one=value1,two=value2)
  -string-slice value
    	 (default one,two)
  -uint value
    	 (default 2)
  -uint-64 value
    	 (default 1)
`, buf.String())
	})
}

func TestUsage(t *testing.T) {
	type Config struct {
		MultiWordName string `usage:"usage goes here"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -multi-word-name string
    	usage goes here
`, buf.String())
}

func TestRenamerOption(t *testing.T) {
	type Config struct {
		Host          string
		MultiWordName string
	}

	var config Config

	filler := flagsfiller.New(flagsfiller.WithFieldRenamer(strcase.ToSnake))

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{"--host", "h1", "--multi_word_name", "val1"})
	require.NoError(t, err)

	assert.Equal(t, "h1", config.Host)
	assert.Equal(t, "val1", config.MultiWordName)
}

func TestNestedFields(t *testing.T) {
	type Config struct {
		Host         string
		SomeGrouping struct {
			SomeField string
		}
		ALLCAPS struct {
			ALLCAPS string
		}
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{"--host", "h1", "--some-grouping-some-field", "val1", "--allcaps-allcaps", "val2"})
	require.NoError(t, err)

	assert.Equal(t, "h1", config.Host)
	assert.Equal(t, "val1", config.SomeGrouping.SomeField)
	assert.Equal(t, "val2", config.ALLCAPS.ALLCAPS)
}

func TestNestedAdjacentFields(t *testing.T) {
	type SomeGrouping struct {
		SomeField  string
		EvenDeeper struct {
			Deepest string
		}
	}
	type Config struct {
		Host         string
		SomeGrouping SomeGrouping
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{"--host", "h1", "--some-grouping-some-field", "val1"})
	require.NoError(t, err)

	assert.Equal(t, "h1", config.Host)
	assert.Equal(t, "val1", config.SomeGrouping.SomeField)

	var buf bytes.Buffer
	flagset.SetOutput(&buf)
	flagset.PrintDefaults()

	assert.Equal(t, `  -host string
    	
  -some-grouping-even-deeper-deepest string
    	
  -some-grouping-some-field string
    	
`, buf.String())
}

func TestNestedUnexportedFields(t *testing.T) {
	type Config struct {
		Host        string
		hiddenField struct {
			SomeField    string
			anotherField string
		}
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	var buf bytes.Buffer
	flagset.SetOutput(&buf)
	flagset.PrintDefaults()

	assert.Equal(t, `  -host string
    	
`, buf.String())
}

func TestNestedStructPtr(t *testing.T) {
	type Nested struct {
		SomeField string
	}
	type Config struct {
		Host         string
		SomeGrouping *Nested
		Inner        struct {
			Deeper *Nested
		}
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{
		"--host", "h1",
		"--some-grouping-some-field", "val1",
		"--inner-deeper-some-field", "val2",
	})
	require.NoError(t, err)
	require.NoError(t, err)

	assert.Equal(t, "h1", config.Host)
	assert.Equal(t, "val1", config.SomeGrouping.SomeField)
	assert.Equal(t, "val2", config.Inner.Deeper.SomeField)
}

func TestNestedUnexportedStructPtr(t *testing.T) {
	type Nested struct {
		SomeField string
	}
	type Config struct {
		Host        string
		hiddenField *Nested
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	var buf bytes.Buffer
	flagset.SetOutput(&buf)
	flagset.PrintDefaults()

	assert.Equal(t, `  -host string
    	
`, buf.String())
}

func TestPtrField(t *testing.T) {
	type Config struct {
		// this should get ignored only inner struct pointers are supported
		Host *string
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	var buf bytes.Buffer
	flagset.SetOutput(&buf)
	flagset.PrintDefaults()

	// not in usage
	assert.Equal(t, "", buf.String())
}

func TestDuration(t *testing.T) {
	type Config struct {
		Timeout time.Duration
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{"--timeout", "10s"})
	require.NoError(t, err)

	assert.Equal(t, 10*time.Second, config.Timeout)
}

func TestDurationUnit(t *testing.T) {
	t.Setenv("GF_TIMEOUT", "500")
	var config struct {
		Timeout time.Duration `duration-unit:"s" env:"GF_TIMEOUT" aliases:"t"`
		Delay   time.Duration `duration-unit:"ms" default:"1.5"`
		Limit   time.Duration `duration-unit:"h" default:"30m"`
	}
	var fs flag.FlagSet
	require.NoError(t, flagsfiller.New().Fill(&fs, &config))
	assert.Equal(t, 500*time.Second, config.Timeout)
	assert.Equal(t, 1500*time.Microsecond, config.Delay)
	assert.Equal(t, 30*time.Minute, config.Limit)
	require.NoError(t, fs.Parse([]string{"-t", "-2.5", "-delay", "2m3s", "-limit", "2"}))
	assert.Equal(t, -2500*time.Millisecond, config.Timeout)
	assert.Equal(t, 2*time.Minute+3*time.Second, config.Delay)
	assert.Equal(t, 2*time.Hour, config.Limit)
	assert.Equal(t, config.Timeout, fs.Lookup("timeout").Value.(flag.Getter).Get())
}

func TestDurationUnitIsOptIn(t *testing.T) {
	var config struct {
		Wait   time.Duration `duration-unit:"ms"`
		Strict time.Duration
	}
	var fs flag.FlagSet
	require.NoError(t, flagsfiller.New().Fill(&fs, &config))
	require.Error(t, fs.Set("strict", "3"))
	for _, bad := range []string{"", "1m30", "1x", "1.2.3", "9223372036854775807"} {
		assert.Error(t, fs.Set("wait", bad), bad)
	}
	require.NoError(t, fs.Set("wait", "3"))
	assert.Equal(t, 3*time.Millisecond, config.Wait)
}

func TestDurationUnitWithCustomType(t *testing.T) {
	type Timeout time.Duration
	var config struct {
		Wait Timeout `type:"duration" duration-unit:"m" default:"3"`
	}
	var fs flag.FlagSet
	require.NoError(t, flagsfiller.New().Fill(&fs, &config))
	assert.Equal(t, Timeout(3*time.Minute), config.Wait)
	require.NoError(t, fs.Set("wait", ".5"))
	assert.Equal(t, Timeout(30*time.Second), config.Wait)
}

func TestDurationUnitWithPflag(t *testing.T) {
	var config struct {
		Delay time.Duration `duration-unit:"ms"`
	}
	config.Delay = time.Second
	var fs flag.FlagSet
	require.NoError(t, flagsfiller.New().Fill(&fs, &config))
	assert.Equal(t, "1s", fs.Lookup("delay").DefValue)
	var flags pflag.FlagSet
	flags.AddGoFlagSet(&fs)
	require.NoError(t, flags.Parse([]string{"--delay", "250"}))
	got, err := flags.GetDuration("delay")
	require.NoError(t, err)
	assert.Equal(t, 250*time.Millisecond, got)
}

func TestInvalidDurationUnit(t *testing.T) {
	var config struct {
		Timeout time.Duration `duration-unit:"minutes"`
	}
	var fs flag.FlagSet
	require.Error(t, flagsfiller.New().Fill(&fs, &config))
}

func TestNumbers(t *testing.T) {
	type Config struct {
		ValFloat64 float64 `default:"3.14"`
		ValInt64   int64   `default:"43"`
		ValInt     int     `default:"44"`
		ValUint64  uint64  `default:"45"`
		ValUint    uint    `default:"46"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -val-float-64 float
    	 (default 3.14)
  -val-int int
    	 (default 44)
  -val-int-64 int
    	 (default 43)
  -val-uint uint
    	 (default 46)
  -val-uint-64 uint
    	 (default 45)
`, buf.String())
}

func TestDefaultsViaLiteral(t *testing.T) {
	type Nested struct {
		Exported   string
		unExported string
	}
	type Config struct {
		Host    string
		Enabled bool
		Timeout time.Duration
		Nested  *Nested
	}

	config := Config{
		Host:    "h1",
		Enabled: true,
		Timeout: 5 * time.Second,
		Nested: &Nested{
			Exported:   "exported",
			unExported: "un-exported",
		},
	}

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, "un-exported", config.Nested.unExported)

	assert.Equal(t, `
  -enabled
    	 (default true)
  -host string
    	 (default "h1")
  -nested-exported string
    	 (default "exported")
  -timeout duration
    	 (default 5s)
`, buf.String())
}

func TestDefaultsViaTag(t *testing.T) {
	type Config struct {
		Host    string        `default:"h1"`
		Enabled bool          `default:"true"`
		Timeout time.Duration `default:"5s"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -enabled
    	 (default true)
  -host string
    	 (default "h1")
  -timeout duration
    	 (default 5s)
`, buf.String())
}

func TestSimpleTypeDefaultsViaTag(t *testing.T) {
	type Config struct {
		Count int16 `default:"42"`
	}

	flagsfiller.RegisterSimpleType(func(s string, tag reflect.StructTag) (int16, error) {
		i, err := strconv.ParseInt(s, 10, 16)
		return int16(i), err
	})

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -count value
    	 (default 42)
`, buf.String())
}

func TestBadDefaultsViaTag(t *testing.T) {
	type BadBoolConfig struct {
		Enabled bool `default:"wrong"`
	}
	type BadDurationConfig struct {
		Timeout time.Duration `default:"wrong"`
	}

	tests := []struct {
		Name   string
		Config interface{}
	}{
		{Name: "bool", Config: &BadBoolConfig{}},
		{Name: "duration", Config: &BadDurationConfig{}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			filler := flagsfiller.New()

			var flagset flag.FlagSet
			err := filler.Fill(&flagset, tt.Config)
			require.Error(t, err)
		})
	}
}

func TestBadFieldErrorMessage(t *testing.T) {
	type BadBoolConfig struct {
		Enabled bool `default:"wrong"`
	}

	var config BadBoolConfig

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.Error(t, err)
	assert.Equal(t, "failed to process Enabled of flagsfiller_test.BadBoolConfig: failed to parse default into bool: strconv.ParseBool: parsing \"wrong\": invalid syntax", err.Error())
}

func TestHiddenFields(t *testing.T) {
	type Config struct {
		hidden string
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	var buf bytes.Buffer
	flagset.SetOutput(&buf)
	flagset.PrintDefaults()

	// not in usage
	assert.Equal(t, "", buf.String())
}

func TestStringSlice(t *testing.T) {
	type Config struct {
		NoDefault       []string
		InstanceDefault []string
		TagDefault      []string `default:"one,two"`
		TagOverride     []string `default:"one,two" override-value:"true"`
	}

	var config Config
	config.InstanceDefault = []string{"apple", "orange"}

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -instance-default value
    	 (default apple,orange)
  -no-default value
    	
  -tag-default value
    	 (default one,two)
  -tag-override value
    	 (default one,two)
`, buf.String())

	err = flagset.Parse([]string{
		"--no-default", "nd1",
		"--no-default", "nd2",
		"--no-default", "nd3,nd4",
		"--no-default", "nd5\nnd6",
		"--tag-default", "three",
		"--tag-override", "three",
	})
	require.NoError(t, err)

	assert.Equal(t, []string{"nd1", "nd2", "nd3", "nd4", "nd5", "nd6"}, config.NoDefault)
	assert.Equal(t, []string{"apple", "orange"}, config.InstanceDefault)
	assert.Equal(t, []string{"one", "two", "three"}, config.TagDefault)
	assert.Equal(t, []string{"three"}, config.TagOverride)
}

func TestStringSliceWithEmptyValuePattern(t *testing.T) {
	type Config struct {
		NoDefault  []string
		TagDefault []string `default:"one,two"`
	}

	var config Config
	filler := flagsfiller.New(flagsfiller.WithValueSplitPattern(""))

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{
		"--no-default", "nd1,nd2",
		"--no-default", "nd3",
	})
	require.NoError(t, err)

	assert.Equal(t, []string{"nd1,nd2", "nd3"}, config.NoDefault)
	assert.Equal(t, []string{"one,two"}, config.TagDefault)
}

func TestStringToStringMap(t *testing.T) {
	type Config struct {
		NoDefault       map[string]string
		InstanceDefault map[string]string
		TagDefault      map[string]string `default:"fruit=apple,veggie=carrot"`
	}

	var config Config
	config.InstanceDefault = map[string]string{"fruit": "orange"}

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	// using regexp assertion since -tag-default's map entries can be either order
	assert.Regexp(t, `
  -instance-default value
    	 \(default fruit=orange\)
  -no-default value
    	
  -tag-default value
    	 \(default (veggie=carrot,fruit=apple|fruit=apple,veggie=carrot)\)
`, buf.String())

	err = flagset.Parse([]string{
		"--no-default",
		"k1=v1",
		"--no-default",
		"k2=v2,k3=v3\nk4=v4\n",
	})
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"k1": "v1", "k2": "v2", "k3": "v3", "k4": "v4"}, config.NoDefault)
	assert.Equal(t, map[string]string{"fruit": "apple", "veggie": "carrot"}, config.TagDefault)
}

func TestStringToIntMap(t *testing.T) {
	type Config struct {
		Counts map[string]int `default:"red=2,green=-1" env:"GF_COUNTS" aliases:"c"`
		Ports  map[string]int
		Limits map[string]int
	}

	t.Setenv("GF_COUNTS", "green=3,blue=0")
	config := Config{Ports: map[string]int{"http": 80}}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	require.NoError(t, flagsfiller.New().Fill(fs, &config))
	require.NotNil(t, fs.Lookup("counts"))
	require.NotNil(t, config.Limits)
	assert.Equal(t, map[string]int{"red": 2, "green": 3, "blue": 0}, config.Counts)
	assert.Contains(t, grabUsage(fs).String(), "default http=80")

	require.NoError(t, fs.Parse([]string{
		"--counts", "red=-4, yellow=6\n\norange=3",
		"--c", "yellow=7",
		"--ports", "https=443",
		"--limits=low=1,low=2",
	}))
	assert.Equal(t, map[string]int{"red": -4, "green": 3, "blue": 0, "yellow": 7, "orange": 3}, config.Counts)
	assert.Equal(t, map[string]int{"http": 80, "https": 443}, config.Ports)
	assert.Equal(t, map[string]int{"low": 2}, config.Limits)
}

func TestStringToIntMapInvalidEntry(t *testing.T) {
	config := struct{ Counts map[string]int }{Counts: map[string]int{"old": 3}}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	require.NoError(t, flagsfiller.New().Fill(fs, &config))
	require.NotNil(t, fs.Lookup("counts"))

	for _, input := range []string{"missing", "count=", "count=one", "count=1=2", "count=9223372036854775808"} {
		err := fs.Set("counts", "old=4,new=2,"+input)
		require.Error(t, err, input)
		assert.Equal(t, map[string]int{"old": 3}, config.Counts)
	}
}

func TestStringToIntMapInvalidDefaultsAndEnv(t *testing.T) {
	var defaults struct {
		Counts map[string]int `default:"red=invalid"`
	}
	err := flagsfiller.New().Fill(new(flag.FlagSet), &defaults)
	require.ErrorContains(t, err, "red")
	assert.Nil(t, defaults.Counts)

	t.Setenv("GF_COUNTS", "red=3,blue=invalid")
	var config struct {
		Counts map[string]int `env:"GF_COUNTS" default:"red=2"`
	}
	err = flagsfiller.New().Fill(new(flag.FlagSet), &config)
	require.ErrorContains(t, err, "GF_COUNTS")
	assert.Equal(t, map[string]int{"red": 2}, config.Counts)
}

func TestStringToIntMapWithPFlag(t *testing.T) {
	var config struct {
		Counts map[string]int `type:"stringMap" required:"true"`
	}
	filler := flagsfiller.New()
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	require.NoError(t, filler.Fill(fs, &config))
	require.Error(t, filler.Verify())

	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	flags.AddGoFlagSet(fs)
	require.NoError(t, flags.Parse([]string{"--counts=red=0"}))
	require.NoError(t, filler.Verify())
	assert.Equal(t, map[string]int{"red": 0}, config.Counts)
	assert.Equal(t, "map[string]int", flags.Lookup("counts").Value.Type())
}

func TestUsagePlaceholders(t *testing.T) {
	type Config struct {
		SomeUrl string `usage:"a [URL] to configure"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -some-url URL
    	a URL to configure
`, buf.String())
}

func TestParse(t *testing.T) {
	type Config struct {
		Host string
	}

	var config Config
	os.Args = []string{"app", "--host", "host-a"}

	err := flagsfiller.Parse(&config)
	assert.NoError(t, err)

	require.Equal(t, "host-a", config.Host)
}

func TestParseError(t *testing.T) {
	type Config struct {
		BadDefault int `default:"not an int"`
	}

	var config Config
	os.Args = []string{"app", "--bad-default", "5"}

	err := flagsfiller.Parse(&config)
	assert.Error(t, err)
}

func TestIgnoreNonExportedFields(t *testing.T) {
	type Config struct {
		Host        string
		hiddenField string
	}

	var config Config
	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -host string
    	
`, buf.String())
}

func TestIgnoreNonExportedStructFields(t *testing.T) {
	type Config struct {
		Host   string
		nested struct {
			NotVisible string
		}
	}

	var config Config
	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -host string
    	
`, buf.String())
}

func TestWithEnv(t *testing.T) {
	type Config struct {
		Host          string `default:"localhost" usage:"the host to use"`
		MultiWordName string
	}

	var config Config

	assert.NoError(t, os.Setenv("APP_HOST", "host from env"))
	assert.NoError(t, os.Setenv("APP_MULTI_WORD_NAME", "value from env"))

	filler := flagsfiller.New(flagsfiller.WithEnv("App"))

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -host string
    	the host to use (env APP_HOST) (default "localhost")
  -multi-word-name string
    	 (env APP_MULTI_WORD_NAME)
`, buf.String())

	err = flagset.Parse([]string{"--host", "host from args"})
	require.NoError(t, err)

	assert.Equal(t, "host from args", config.Host)
	assert.Equal(t, "value from env", config.MultiWordName)
}

func TestWithEnvOverride(t *testing.T) {
	type Config struct {
		Host string `env:"SERVER_ADDRESS"`
	}

	var config Config

	filler := flagsfiller.New(flagsfiller.WithEnv("App"))

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -host string
    	 (env SERVER_ADDRESS)
`, buf.String())
}

func TestWithEnvOverrideDisable(t *testing.T) {
	type Config struct {
		Host string `env:"" usage:"arg only"`
	}

	var config Config

	filler := flagsfiller.New(flagsfiller.WithEnv("App"))

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -host string
    	arg only
`, buf.String())
}

func TestNoSetFromEnv(t *testing.T) {
	type Config struct {
		Host string `usage:"arg only"`
	}

	var config Config

	assert.NoError(t, os.Setenv("APP_HOST", "host from env"))

	filler := flagsfiller.New(
		flagsfiller.WithEnv("App"),
		flagsfiller.NoSetFromEnv(),
	)

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	buf := grabUsage(&flagset)

	assert.Empty(t, config.Host)

	assert.Equal(t, `
  -host string
    	arg only (env APP_HOST)
`, buf.String())
}

func TestIgnoreEnvErrors(t *testing.T) {
	type Config struct {
		Count int
	}

	var config Config

	assert.NoError(t, os.Setenv("APP_COUNT", "not-an-int"))
	defer os.Unsetenv("APP_COUNT")

	t.Run("error ignored", func(t *testing.T) {
		filler := flagsfiller.New(
			flagsfiller.WithEnv("App"),
			flagsfiller.IgnoreEnvErrors(),
		)

		var flagset flag.FlagSet
		err := filler.Fill(&flagset, &config)
		require.NoError(t, err)
		assert.Equal(t, 0, config.Count)
	})

	t.Run("error not ignored", func(t *testing.T) {
		filler := flagsfiller.New(
			flagsfiller.WithEnv("App"),
		)

		var flagset flag.FlagSet
		err := filler.Fill(&flagset, &config)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to set from environment variable APP_COUNT")
	})
}

func TestFlagNameOverride(t *testing.T) {
	type Config struct {
		Host        string `flag:"server_address" usage:"address of server"`
		GetsIgnored string `flag:""`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)
	buf := grabUsage(&flagset)

	assert.Equal(t, `
  -server_address string
    	address of server
`, buf.String())
}

func TestFlatten(t *testing.T) {
	type Config struct {
		Flattened struct {
			FlattenedField string
		} `flatten:"true"`
		PtrFlattened *struct {
			PtrFlattenedField string
		} `flatten:"true"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{
		"--flattened-field", "val1",
		"--ptr-flattened-field", "val2",
	})
	require.NoError(t, err)
	require.NoError(t, err)

	assert.Equal(t, "val1", config.Flattened.FlattenedField)
	assert.Equal(t, "val2", config.PtrFlattened.PtrFlattenedField)
}

type flagSet interface {
	SetOutput(io.Writer)
	PrintDefaults()
}

func grabUsage(flagset flagSet) *bytes.Buffer {
	var buf bytes.Buffer
	buf.Write([]byte{'\n'})
	// start with newline to make expected string nicer below
	flagset.SetOutput(&buf)
	flagset.PrintDefaults()
	return &buf
}

func ExampleWithEnv() {
	type Config struct {
		MultiWordName string
	}

	// simulate env variables from program invocation
	_ = os.Setenv("MY_APP_MULTI_WORD_NAME", "from env")

	var config Config

	// enable environment variable processing with given prefix
	filler := flagsfiller.New(flagsfiller.WithEnv("MyApp"))
	var flagset flag.FlagSet
	_ = filler.Fill(&flagset, &config)

	// simulate no args passed in
	_ = flagset.Parse([]string{})

	fmt.Println(config.MultiWordName)
	// Output:
	// from env
}

func TestTypeNamesWithPFlag(t *testing.T) {
	type Config struct {
		Enabled bool
		Timeout time.Duration
		Count   int16
		Hosts   []string
		Map     map[string]string
	}

	flagsfiller.RegisterSimpleType(func(s string, tag reflect.StructTag) (int16, error) {
		i, err := strconv.ParseInt(s, 10, 16)
		return int16(i), err
	})

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	var pflagSet pflag.FlagSet
	pflagSet.AddGoFlagSet(&flagset)

	buf := grabUsage(&pflagSet)

	assert.Equal(t, `
      --count int16             
      --enabled                 
      --hosts []string          
      --map map[string]string   
      --timeout duration         (default 0s)
`, buf.String())
}

func TestRequiredFieldSet(t *testing.T) {
	type Config struct {
		Host     string `required:"true" usage:"the host"`
		Optional string `usage:"optional field"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{"--host", "example.com"})
	require.NoError(t, err)

	err = filler.Verify()
	assert.NoError(t, err)
	assert.Equal(t, "example.com", config.Host)
}

func TestRequiredFieldNotSet(t *testing.T) {
	type Config struct {
		Host     string `required:"true" usage:"the host"`
		Optional string `usage:"optional field"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{"--optional", "value"})
	require.NoError(t, err)

	err = filler.Verify()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "required flags not set")
	assert.Contains(t, err.Error(), "host")
}

func TestRequiredFieldWithDefault(t *testing.T) {
	type Config struct {
		Host string `required:"true" default:"localhost" usage:"the host"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be both required and have a default")
	assert.Contains(t, err.Error(), "\"Host\"")
}

func TestMultipleRequiredFields(t *testing.T) {
	type Config struct {
		Host     string `required:"true" usage:"the host"`
		Port     int    `required:"true" usage:"the port"`
		Optional string `usage:"optional field"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	// Set only host, not port
	err = flagset.Parse([]string{"--host", "example.com"})
	require.NoError(t, err)

	err = filler.Verify()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "required flags not set")
	assert.Contains(t, err.Error(), "port")
	assert.NotContains(t, err.Error(), "host")
}

func TestMultipleRequiredFieldsAllMissing(t *testing.T) {
	type Config struct {
		Host string `required:"true" usage:"the host"`
		Port int    `required:"true" usage:"the port"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{})
	require.NoError(t, err)

	err = filler.Verify()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "required flags not set")
	assert.Contains(t, err.Error(), "host")
	assert.Contains(t, err.Error(), "port")
}

func TestRequiredNestedField(t *testing.T) {
	type Config struct {
		Database struct {
			Host string `required:"true" usage:"database host"`
			Port int    `usage:"database port"`
		}
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	err = flagset.Parse([]string{"--database-port", "5432"})
	require.NoError(t, err)

	err = filler.Verify()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "required flags not set")
	assert.Contains(t, err.Error(), "database-host")
}

func TestRequiredFieldWithEnv(t *testing.T) {
	type Config struct {
		Host string `required:"true" usage:"the host"`
	}

	var config Config

	assert.NoError(t, os.Setenv("APP_HOST", "env-host"))
	defer os.Unsetenv("APP_HOST")

	filler := flagsfiller.New(flagsfiller.WithEnv("App"))

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	// Don't pass --host flag, should be set from env
	err = flagset.Parse([]string{})
	require.NoError(t, err)

	// Should pass because env var set the value
	err = filler.Verify()
	assert.NoError(t, err)
	assert.Equal(t, "env-host", config.Host)
}

func TestRequiredBoolField(t *testing.T) {
	type Config struct {
		EnableFeature bool `required:"true" usage:"enable the feature"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	// Bool flag not set - should be false (zero value)
	err = flagset.Parse([]string{})
	require.NoError(t, err)

	err = filler.Verify()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "enable-feature")

	// Now set it
	config.EnableFeature = false // reset
	err = flagset.Parse([]string{"--enable-feature"})
	require.NoError(t, err)

	err = filler.Verify()
	assert.NoError(t, err)
	assert.True(t, config.EnableFeature)
}

func TestRequiredDurationField(t *testing.T) {
	type Config struct {
		Timeout time.Duration `required:"true" usage:"timeout duration"`
	}

	var config Config

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	// Duration not set - should be zero
	err = flagset.Parse([]string{})
	require.NoError(t, err)

	err = filler.Verify()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout")

	// Now set it
	config.Timeout = 0 // reset
	err = flagset.Parse([]string{"--timeout", "5s"})
	require.NoError(t, err)

	err = filler.Verify()
	assert.NoError(t, err)
	assert.Equal(t, 5*time.Second, config.Timeout)
}

func TestRequiredFieldWithInstanceDefault(t *testing.T) {
	type Config struct {
		Host string `required:"true" usage:"the host"`
		Port int    `usage:"the port"`
	}

	// Initialize with non-zero value
	config := Config{
		Host: "preset-host",
		Port: 8080,
	}

	filler := flagsfiller.New()

	var flagset flag.FlagSet
	err := filler.Fill(&flagset, &config)
	require.NoError(t, err)

	// Parse without providing --host flag
	err = flagset.Parse([]string{"--port", "9000"})
	require.NoError(t, err)

	// Should pass because Host has instance default (non-zero value)
	err = filler.Verify()
	assert.NoError(t, err)
	assert.Equal(t, "preset-host", config.Host)
	assert.Equal(t, 9000, config.Port)
}

func TestRequiredSliceAndMapFields(t *testing.T) {
	type Config struct {
		Hosts    []string          `required:"true" usage:"list of hosts"`
		Settings map[string]string `required:"true" usage:"settings map"`
	}

	t.Run("not set", func(t *testing.T) {
		var config Config

		filler := flagsfiller.New()

		var flagset flag.FlagSet
		err := filler.Fill(&flagset, &config)
		require.NoError(t, err)

		err = flagset.Parse([]string{})
		require.NoError(t, err)

		err = filler.Verify()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "hosts")
		assert.Contains(t, err.Error(), "settings")
	})

	t.Run("set", func(t *testing.T) {
		var config Config

		filler := flagsfiller.New()

		var flagset flag.FlagSet
		err := filler.Fill(&flagset, &config)
		require.NoError(t, err)

		err = flagset.Parse([]string{"--hosts", "host1,host2", "--settings", "key1=val1"})
		require.NoError(t, err)

		err = filler.Verify()
		assert.NoError(t, err)
		assert.Equal(t, []string{"host1", "host2"}, config.Hosts)
		assert.Equal(t, map[string]string{"key1": "val1"}, config.Settings)
	})
}

func TestMultipleFillCallsWithDifferentStructs(t *testing.T) {
	type Config1 struct {
		Host string `required:"true" usage:"the host"`
	}
	type Config2 struct {
		Port int `required:"true" usage:"the port"`
	}

	var config1 Config1
	var config2 Config2

	filler := flagsfiller.New()

	// Fill with first struct
	var flagset1 flag.FlagSet
	err := filler.Fill(&flagset1, &config1)
	require.NoError(t, err)

	// Fill with second struct (should not interfere with first)
	var flagset2 flag.FlagSet
	err = filler.Fill(&flagset2, &config2)
	require.NoError(t, err)

	// Parse both
	err = flagset1.Parse([]string{"--host", "example.com"})
	require.NoError(t, err)

	err = flagset2.Parse([]string{"--port", "8080"})
	require.NoError(t, err)

	// Verify should check all required fields from both Fill calls
	err = filler.Verify()
	assert.NoError(t, err)
	assert.Equal(t, "example.com", config1.Host)
	assert.Equal(t, 8080, config2.Port)
}

func TestMultipleFillCallsWithMissingRequired(t *testing.T) {
	type Config1 struct {
		Host string `required:"true" usage:"the host"`
	}
	type Config2 struct {
		Port int `required:"true" usage:"the port"`
	}

	var config1 Config1
	var config2 Config2

	filler := flagsfiller.New()

	var flagset1 flag.FlagSet
	err := filler.Fill(&flagset1, &config1)
	require.NoError(t, err)

	var flagset2 flag.FlagSet
	err = filler.Fill(&flagset2, &config2)
	require.NoError(t, err)

	// Parse only config1, not config2
	err = flagset1.Parse([]string{"--host", "example.com"})
	require.NoError(t, err)

	err = flagset2.Parse([]string{})
	require.NoError(t, err)

	// Verify should fail because config2.Port is missing
	err = filler.Verify()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "port")
	assert.NotContains(t, err.Error(), "host")
}
