---
name: orbel-validation
description: Validate the input of an Orbel Go endpoint with rules. Use when a route takes a body, a query string or an uploaded file.
---

# Validate input

Rules are text on the route: `.Rules(orbel.Rules{"email": "required|email|unique:users", "name": "string|max:80"})`.
Only the fields that have rules reach `r.Input()`. A failure answers `422` with every failing field:
`{"errors": {"email": ["The email field must be a valid email address."]}}`.

| Rule | Meaning |
| --- | --- |
| `required`, `nullable` | must be sent and not empty; may be `null` |
| `string`, `integer`, `numeric`, `boolean`, `array` | type of the value |
| `email`, `url`, `date`, `uuid` | format of a string (`date` is `2026-12-31`) |
| `min:3`, `max:80` | length of a string, value of a number, count of an array, size of a file in KB |
| `in:a,b` | one of the values; `"sort": "in:id,-id,name"` allows the sorts of a list |
| `unique:users` | no other row of the table holds the value |
| `file`, `image` | an uploaded file; a JPEG, PNG, GIF or WebP image, read from its content |

A query string is typed by its rules: `?rank=2` with `integer` gives `2`. On a `PATCH`, leave out `required`.

## Uploads

A route with `file` or `image` takes `multipart/form-data`. Store the file with
`path, err := app.Upload(r.Input().File("avatar"), "avatars")`: it keeps a random name in `storage/uploads/avatars`
and returns `uploads/avatars/9f2c1ab3e4d5f607.png`, to save in the model.
