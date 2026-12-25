## JSON

Go offers built-in support for JSON encoding and
decoding, including to and from built-in and custom
data types.

```go
package main

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"strings"
)
```

We'll use these two structs to demonstrate encoding and
decoding of custom types below.

```go
type response1 struct {
	Page   int
	Fruits []string
}
```

Only exported fields will be encoded/decoded in JSON.
Fields must start with capital letters to be exported.

```go
type response2 struct {
	Page   int      `json:"page"`
	Fruits []string `json:"fruits"`
}

func main() {
```

First we'll look at encoding basic data types to
JSON strings. Here are some examples for atomic
values.

```go
bolB, _ := json.Marshal(true)
fmt.Println(string(bolB))

intB, _ := json.Marshal(1)
fmt.Println(string(intB))

fltB, _ := json.Marshal(2.34)
fmt.Println(string(fltB))

strB, _ := json.Marshal("gopher")
fmt.Println(string(strB))
```

And here are some for slices and maps, which encode
to JSON arrays and objects as you'd expect.

```go
slcD := []string{"apple", "peach", "pear"}
slcB, _ := json.Marshal(slcD)
fmt.Println(string(slcB))

mapD := map[string]int{"apple": 5, "lettuce": 7}
mapB, _ := json.Marshal(mapD, json.Deterministic(true))
fmt.Println(string(mapB))
```

Unlike `encoding/json`, this package writes the entries
of a map in no particular order; the option
`json.Deterministic(true)` sorts them by key.

The JSON package can automatically encode your
custom data types. It will only include exported
fields in the encoded output and will by default
use those names as the JSON keys.

```go
res1D := &response1{
	Page:   1,
	Fruits: []string{"apple", "peach", "pear"}}
res1B, _ := json.Marshal(res1D)
fmt.Println(string(res1B))
```

You can use tags on struct field declarations
to customize the encoded JSON key names. Check the
definition of `response2` above to see an example
of such tags.

```go
res2D := &response2{
	Page:   1,
	Fruits: []string{"apple", "peach", "pear"}}
res2B, _ := json.Marshal(res2D)
fmt.Println(string(res2B))
```

Now let's look at decoding JSON data into Go
values. Here's an example for a generic data
structure.

```go
byt := []byte(`{"num":6.13,"strs":["a","b"]}`)
```

We need to provide a variable where the JSON
package can put the decoded data. This
`map[string]any` will hold a map of strings
to arbitrary data types.

```go
var dat map[string]any
```

Here's the actual decoding, and a check for
associated errors.
For the sake of brevity we ignore the errors in
these examples; in real code, you should always check
for errors and act upon them.

```go
if err := json.Unmarshal(byt, &dat); err != nil {
	panic(err)
}
fmt.Println(dat)
```

In order to use the values in the decoded map,
we'll need to convert them to their appropriate type.
For example here we convert the value in `num` to
the expected `float64` type.

```go
num := dat["num"].(float64)
fmt.Println(num)
```

Accessing nested data requires a series of
conversions.

```go
strs := dat["strs"].([]any)
str1 := strs[0].(string)
fmt.Println(str1)
```

We can also decode JSON into custom data types.
This has the advantages of adding additional
type-safety to our programs and eliminating the
need for type assertions when accessing the decoded
data.

```go
str := `{"page": 1, "fruits": ["apple", "peach"]}`
res := response2{}
_ = json.Unmarshal([]byte(str), &res)
fmt.Println(res)
fmt.Println(res.Fruits[0])
```

In the examples above we always used bytes and
strings as intermediates between the data and
JSON representation on standard out. We can also
stream JSON encodings directly to `io.Writer`s like
`os.Stdout` or even HTTP response bodies.

```go
d := map[string]int{"apple": 5, "lettuce": 7}
var buf bytes.Buffer
_ = json.MarshalWrite(&buf, d, json.Deterministic(true))
fmt.Println(buf.String())
```

Streaming reads from `io.Reader`s like `os.Stdin`
or HTTP request bodies is done with `json.UnmarshalRead`.

```go
	res1 := response2{}
	_ = json.UnmarshalRead(strings.NewReader(str), &res1)
	fmt.Println(res1)
}
```

The program prints:

```
true
1
2.34
"gopher"
["apple","peach","pear"]
{"apple":5,"lettuce":7}
{"Page":1,"Fruits":["apple","peach","pear"]}
{"page":1,"fruits":["apple","peach","pear"]}
map[num:6.13 strs:[a b]]
6.13
a
{1 [apple peach]}
apple
{"apple":5,"lettuce":7}
{1 [apple peach]}
```

Go 1.27 added `encoding/json/v2` as a new major version
of `encoding/json`. Most code, and the later lessons of
this course, still import `encoding/json`, which keeps its
behaviour and since Go 1.27 runs on the v2 implementation.
Its streaming form is `json.NewEncoder(w).Encode(v)` and
`json.NewDecoder(r).Decode(&v)`. The defaults differ: v2
matches JSON names to fields case-sensitively (v1 ignores
case), writes a nil slice as `[]` and a nil map as `{}`
(v1 writes `null`), does not sort map keys, rejects
duplicate names and invalid UTF-8, and reports an error
for a struct with no exported fields (v1 writes `{}`).

The [encoding/json/v2](https://pkg.go.dev/encoding/json/v2)
documentation lists every option and the differences from
[encoding/json](https://pkg.go.dev/encoding/json).

## XML

Go offers built-in support for XML and XML-like
formats with the `encoding/xml` package.

```go
package main

import (
	"encoding/xml"
	"fmt"
)
```

Plant will be mapped to XML. Similarly to the
JSON examples, field tags contain directives for the
encoder and decoder. Here we use some special features
of the XML package: the `XMLName` field name dictates
the name of the XML element representing this struct;
`id,attr` means that the `Id` field is an XML
_attribute_ rather than a nested element.

```go
type Plant struct {
	XMLName xml.Name `xml:"plant"`
	Id      int      `xml:"id,attr"`
	Name    string   `xml:"name"`
	Origin  []string `xml:"origin"`
}

func (p Plant) String() string {
	return fmt.Sprintf("Plant id=%v, name=%v, origin=%v",
		p.Id, p.Name, p.Origin)
}

func main() {
	coffee := &Plant{Id: 27, Name: "Coffee"}
	coffee.Origin = []string{"Ethiopia", "Brazil"}
```

Emit XML representing our plant; using
`MarshalIndent` to produce a more
human-readable output.

```go
out, _ := xml.MarshalIndent(coffee, " ", "  ")
fmt.Println(string(out))
```

To add a generic XML header to the output, append
it explicitly.

```go
fmt.Println(xml.Header + string(out))
```

Use `Unmarshal` to parse a stream of bytes with XML
into a data structure. If the XML is malformed or
cannot be mapped onto Plant, a descriptive error
will be returned.

```go
var p Plant
if err := xml.Unmarshal(out, &p); err != nil {
	panic(err)
}
fmt.Println(p)

tomato := &Plant{Id: 81, Name: "Tomato"}
tomato.Origin = []string{"Mexico", "California"}
```

The `parent>child>plant` field tag tells the encoder
to nest all `plant`s under `<parent><child>...`

```go
	type Nesting struct {
		XMLName xml.Name `xml:"nesting"`
		Plants  []*Plant `xml:"parent>child>plant"`
	}

	nesting := &Nesting{}
	nesting.Plants = []*Plant{coffee, tomato}

	out, _ = xml.MarshalIndent(nesting, " ", "  ")
	fmt.Println(string(out))
}
```

The program prints:

```
 <plant id="27">
   <name>Coffee</name>
   <origin>Ethiopia</origin>
   <origin>Brazil</origin>
 </plant>
<?xml version="1.0" encoding="UTF-8"?>
 <plant id="27">
   <name>Coffee</name>
   <origin>Ethiopia</origin>
   <origin>Brazil</origin>
 </plant>
Plant id=27, name=Coffee, origin=[Ethiopia Brazil]
 <nesting>
   <parent>
     <child>
       <plant id="27">
         <name>Coffee</name>
         <origin>Ethiopia</origin>
         <origin>Brazil</origin>
       </plant>
       <plant id="81">
         <name>Tomato</name>
         <origin>Mexico</origin>
         <origin>California</origin>
       </plant>
     </child>
   </parent>
 </nesting>
```

## Base64 Encoding

Go provides built-in support for [base64
encoding/decoding](https://en.wikipedia.org/wiki/Base64).

```go
package main
```

This syntax imports the `encoding/base64` package with
the `b64` name instead of the default `base64`. It'll
save us some space below.

```go
import (
	b64 "encoding/base64"
	"fmt"
)

func main() {
```

Here's the `string` we'll encode/decode.

```go
data := "abc123!?$*&()'-=@~"
```

Go supports both standard and URL-compatible
base64. Here's how to encode using the standard
encoder. The encoder requires a `[]byte` so we
convert our `string` to that type.

```go
sEnc := b64.StdEncoding.EncodeToString([]byte(data))
fmt.Println(sEnc)
```

Decoding may return an error, which you can check
if you don't already know the input to be
well-formed.

```go
sDec, _ := b64.StdEncoding.DecodeString(sEnc)
fmt.Println(string(sDec))
fmt.Println()
```

This encodes/decodes using a URL-compatible base64
format.

```go
	uEnc := b64.URLEncoding.EncodeToString([]byte(data))
	fmt.Println(uEnc)
	uDec, _ := b64.URLEncoding.DecodeString(uEnc)
	fmt.Println(string(uDec))
}
```

The string encodes to slightly different values with the
standard and URL base64 encoders (trailing `+` vs `-`)
but they both decode to the original string as desired.

The program prints:

```
YWJjMTIzIT8kKiYoKSctPUB+
abc123!?$*&()'-=@~

YWJjMTIzIT8kKiYoKSctPUB-
abc123!?$*&()'-=@~
```
