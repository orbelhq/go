---
name: orbel-validation
description: Validate the input of an Orbel Go endpoint with validate tags. Use when a route takes a body, a query string or an uploaded file.
---

# Validate input

The input is a struct of `internal/<domain>/params.go`, and the second argument of the handler:

```go
type CreateParams struct {
	Email string `json:"email" validate:"required,email,lowercase,max=254"`
	Name  string `json:"name" validate:"required,max=80"`
}
```

Only the fields of the struct reach the handler. A failure answers `422` with every failing field, before the
handler runs: `{"errors": {"email": ["The email field must be a valid email address."]}}`.

The type comes from the Go type of the field: `string`, `int`, `float64`, `bool`, a slice, a struct or a slice of
them, whose errors name the path of the field, `lines.0.quantity`, or `*multipart.FileHeader` for a file. The `validate` tag adds:

| Tag | Meaning |
| --- | --- |
| `required` | must be sent and not empty |
| `email`, `url`, `date`, `datetime`, `uuid` | format of a string (`date` is `2026-12-31`) |
| `lowercase` | the text is kept in lowercase: `Ada@Example.com` and `ada@example.com` are one unique email |
| `min=3`, `max=80` | length of a string, value of a number, count of a slice, size of a file in KB |
| `oneof=id -id name` | one of the values, separated by spaces; a `Sort` field of a list allows its sorts |
| `image` | a JPEG, PNG, GIF or WebP image, read from its content |

A query string is typed by its field: `?rank=2` on a `Rank int` gives `2`; an `int` refuses `36.0`. On a `PATCH`,
the fields are pointers with `omitempty` and leave out `required`: only the fields sent change. A field that a
client may clear is a `nullable.Value[string]` tagged `json:"seat,omitzero"`: `{"seat": null}` sets it to `null`,
`{}` keeps it.

- A unique value is a tag of the model, `store:"unique"`, with a `UNIQUE` constraint in the migration: `422` by itself.
- That another resource exists is a rule of the service: `s.venues.Find(ctx, in.VenueID)` answers `404` when it does not.

## Uploads

A route whose input has a `*multipart.FileHeader` field takes `multipart/form-data`; any other route answers
415 to it. The handler stores the file with `h.uploads.Store(in.Avatar, "avatars")`, where `h.uploads` is the
`app.Uploads()` given to its constructor: it keeps a random name in `storage/uploads/avatars` and returns
`uploads/avatars/9f2c1ab3e4d5f607.png`, to save in the model. The file keeps its extension only when its content
or a safe name tells its type. `Locate(path)` gives the file on the disk, false for a path that `Store` did not give, and
`Delete(path)` removes it.
