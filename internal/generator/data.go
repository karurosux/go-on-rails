package generator

import (
	"fmt"
	"strings"

	"github.com/karurosux/go-on-rails/internal/fields"
)

// Resource is the data passed to every resource template.
type Resource struct {
	Module           string // app module path
	Name             string // singular snake: "post", "blog_post"
	PkgName          string // Go package: "post", "blogpost"
	NeedsAlias       bool   // import alias needed (name contains "_")
	Pascal           string // Post, BlogPost
	Camel            string // post, blogPost
	Plural           string // posts, blog_posts
	PluralPascal     string // Posts, BlogPosts
	Table            string // == Plural
	Human            string // "Blog post"
	HumanLower       string // "blog post"
	PluralHuman      string // "Blog posts"
	PluralHumanLower string // "blog posts"
	Service          bool
	Protected        bool
	Design           string // installed design pack ("" = native controls)
	Live             bool   // publish mutations + live-refetch pages via realtime
	Headless         bool   // frontend building blocks only: schema, client, props-driven Form
	Mobile           bool   // also generate the Flutter client (model, repository, cubits, pages)
	RouteGroup       string // "api", or "protected" for --protected resources
	HasRequired      bool
	HasSearch        bool
	SearchCols       []string // string/text columns, searchable via ILIKE
	HasTimestamp     bool
	HasBool          bool
	HasTextarea      bool
	HasFile          bool
	NeedsController  bool // Form uses RHF Controller (checkbox or file fields)
	SingleField      bool
	Fields           []FieldData

	CreateCols         string // "title, body, published"
	CreatePlaceholders string // "$1, $2, $3"
}

// FieldData is one field, pre-mapped for every template.
type FieldData struct {
	Column    string // author_id
	GoField   string // AuthorID (matches sqlc)
	GoType    string
	GoPtrType string
	JSONName  string // authorId (matches sqlc json_tags_case_style: camel)
	TSName    string // authorId
	TSType    string
	Zod       string
	DartType  string // Dart model field type: String, int, bool, DateTime
	DartFrom  string // fromJson expression, reads map variable `json`
	DartTo    string // toJson expression on the Input class field
	DartShow  string // display expression on `item`, always a String
	DartInit  string // form controller/state init expression on `item`
	DartGet   string // form submit expression from controller/state
	PgType    string
	Input     fields.Input
	Required  bool
	IsRef     bool
	RefTable  string
	Label     string // "Author id"

	// Pre-built TSX expressions, so templates stay declarative.
	DefaultTS  string // defaultValues entry
	EditExpr   string // reset() value when editing
	SubmitExpr string // API payload value
	CellExpr   string // list table cell
	DetailExpr string // detail page value
}

// BuildResource maps a parsed resource definition onto template data.
func BuildResource(module, name string, fs []fields.Field, service bool) Resource {
	r := Resource{
		Module:       module,
		Name:         name,
		PkgName:      fields.PkgName(name),
		NeedsAlias:   strings.Contains(name, "_"),
		Pascal:       fields.Pascal(name),
		Camel:        fields.Camel(name),
		Plural:       fields.Plural(name),
		PluralPascal: fields.Pascal(fields.Plural(name)),
		Service:      service,
		RouteGroup:   "api",
		SingleField:  len(fs) == 1,
	}
	r.Table = r.Plural
	r.Human = fields.Humanize(name)
	r.HumanLower = strings.ToLower(r.Human)
	r.PluralHuman = fields.Humanize(r.Plural)
	r.PluralHumanLower = strings.ToLower(r.PluralHuman)

	cols := make([]string, 0, len(fs))
	phs := make([]string, 0, len(fs))
	for i, f := range fs {
		m := f.Mapping()
		fd := FieldData{
			Column:    f.Column(),
			GoField:   fields.Pascal(f.Column()),
			GoType:    m.Go,
			GoPtrType: m.GoPtr,
			JSONName:  fields.Camel(f.Column()),
			TSName:    fields.Camel(f.Column()),
			TSType:    m.TS,
			Zod:       m.Zod,
			PgType:    m.Postgres,
			Input:     m.Input,
			Required:  m.Required,
			IsRef:     f.Type == fields.TypeReferences,
			RefTable:  f.RefTable(),
			Label:     fields.Humanize(f.Column()),
		}
		fillTSX(&fd, f.Type)
		fillDart(&fd, f.Type)

		if m.Required {
			r.HasRequired = true
		}
		if f.Type == fields.TypeTimestamp {
			r.HasTimestamp = true
		}
		if f.Type == fields.TypeBool {
			r.HasBool = true
		}
		if m.Input == fields.InputTextarea {
			r.HasTextarea = true
		}
		if f.Type == fields.TypeString || f.Type == fields.TypeText {
			r.HasSearch = true
			r.SearchCols = append(r.SearchCols, fd.Column)
		}
		if f.Type == fields.TypeFile {
			r.HasFile = true
		}
		cols = append(cols, fd.Column)
		phs = append(phs, fmt.Sprintf("$%d", i+1))
		r.Fields = append(r.Fields, fd)
	}
	r.CreateCols = strings.Join(cols, ", ")
	r.CreatePlaceholders = strings.Join(phs, ", ")
	r.NeedsController = r.HasBool || r.HasFile
	return r
}

// fillDart precomputes the Dart expressions the mobile templates drop in.
// The generated model has non-nullable fields (gor columns are NOT NULL),
// so every expression can assume the value is present.
func fillDart(fd *FieldData, t fields.Type) {
	m, _ := fields.MappingFor(t)
	fd.DartType = m.Dart
	name := fd.TSName // Dart fields use the same lowerCamel names as JSON
	jsonVal := fmt.Sprintf("json['%s']", fd.JSONName)
	item := "item." + name

	switch t {
	case fields.TypeInt, fields.TypeBigint:
		fd.DartFrom = fmt.Sprintf("(%s as num).toInt()", jsonVal)
		fd.DartTo = name
		fd.DartShow = fmt.Sprintf("'$%s'", "{"+item+"}")
		fd.DartInit = fmt.Sprintf("'$%s'", "{"+item+"}")
		fd.DartGet = fmt.Sprintf("int.tryParse(_%sController.text) ?? 0", name)
	case fields.TypeBool:
		fd.DartFrom = fmt.Sprintf("%s as bool", jsonVal)
		fd.DartTo = name
		fd.DartShow = fmt.Sprintf("%s ? 'Yes' : 'No'", item)
		fd.DartInit = item
		fd.DartGet = "_" + name
	case fields.TypeTimestamp:
		fd.DartFrom = fmt.Sprintf("DateTime.parse(%s as String)", jsonVal)
		fd.DartTo = name + ".toUtc().toIso8601String()"
		fd.DartShow = fmt.Sprintf("%s.toLocal().toString()", item)
		fd.DartInit = item + ".toLocal().toIso8601String()"
		fd.DartGet = fmt.Sprintf("DateTime.parse(_%sController.text)", name)
	default: // string, text, decimal, uuid, references, file
		fd.DartFrom = fmt.Sprintf("%s as String", jsonVal)
		fd.DartTo = name
		fd.DartShow = item
		fd.DartInit = item
		fd.DartGet = fmt.Sprintf("_%sController.text", name)
	}
}

// fillTSX precomputes the TSX expressions each frontend template drops in.
func fillTSX(fd *FieldData, t fields.Type) {
	item := "item." + fd.TSName
	data := "existing.data." + fd.TSName
	val := "values." + fd.TSName

	switch t {
	case fields.TypeBool:
		fd.DefaultTS = "false"
		fd.CellExpr = fmt.Sprintf(`{%s ? "Yes" : "No"}`, item)
	case fields.TypeInt, fields.TypeBigint:
		fd.DefaultTS = "0"
		fd.CellExpr = fmt.Sprintf("{%s}", item)
	case fields.TypeTimestamp:
		fd.DefaultTS = `""`
		fd.CellExpr = fmt.Sprintf("{new Date(%s).toLocaleString()}", item)
	case fields.TypeFile:
		fd.DefaultTS = `""`
		fd.CellExpr = fmt.Sprintf(`{%s ? <a className="underline underline-offset-4" href={%s} target="_blank" rel="noreferrer">file</a> : "—"}`, item, item)
	default:
		fd.DefaultTS = `""`
		fd.CellExpr = fmt.Sprintf("{%s}", item)
	}
	fd.DetailExpr = fd.CellExpr

	if t == fields.TypeTimestamp {
		// datetime-local inputs want "YYYY-MM-DDTHH:mm"; the API wants RFC 3339.
		fd.EditExpr = data + ".slice(0, 16)"
		fd.SubmitExpr = fmt.Sprintf("new Date(%s).toISOString()", val)
	} else {
		fd.EditExpr = data
		fd.SubmitExpr = val
	}
}
