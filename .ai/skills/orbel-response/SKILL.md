---
name: orbel-response
description: Shape what an endpoint of an Orbel Go API returns (public JSON, status codes, RFC 9457 errors). Use when writing the return value of a handler, a response or an error.
---

# Shape a response

| Return | Answer |
| --- | --- |
| `NewResponse(model), err` | `200` with `{"data": ...}` |
| `store.MapPage(page, NewResponse), err` (a `store.Page[Response]`) | `200` with `data` and `meta` |
| `orbel.Created(r.Location(model.ID), NewResponse(model)), nil` (a `*orbel.Response`) | `201` with `Location` |
| `orbel.None{}, err` | `204` |
| `Response{}, problem.New(409, "Already published.")` | an RFC 9457 problem |

A handler never returns a model: `Response`, in `internal/<domain>/interfaces/response.go`, is the public contract, so the
model can change without breaking the clients. `NewResponse` picks the public fields, in `snake_case`, hides the others and
adds the computed ones.

An unknown id answers `404` by itself from the store. A `GET` answers an `ETag` (and `304` to a matching
`If-None-Match`); before a change, `r.CheckPrecondition(NewResponse(current))` answers `412` when `If-Match` names
another version.

# Errors

The use case returns an error, never a status: the store already gives the `404` of an unknown id and the `422` of a taken
unique value. For another refusal, the handler returns `problem.New(status, sentence)`: `409` for a conflict, `403` for a
forbidden action. The `422` of the input comes from its `validate` tags: never build it by hand. Any other error answers
`500`, is logged, and shows its cause only when `APP_DEBUG=true`.
