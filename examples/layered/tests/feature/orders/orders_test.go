package orders_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/orbelhq/go-framework/v2/orbeltest"

	"app/bootstrap"
)

// lines are what the customer of the tests orders.
const lines = `"lines":[{"product":"Lamp","quantity":2,"unit_price":3550}]`

// apiWithOrder is an API of its own, with the path of an order that was placed there.
func apiWithOrder(t *testing.T) (api *orbeltest.Client, path string) {
	t.Helper()

	api = orbeltest.New(t, bootstrap.API)

	return api, place(api, "Ada", "first").Header.Get("Location")
}

// place places an order of this customer, with this Idempotency-Key.
func place(api *orbeltest.Client, customer, key string) *orbeltest.Response {
	return api.Post("/v1/orders", json.RawMessage(`{"customer":"`+customer+`",`+lines+`}`), "Idempotency-Key", key)
}

func TestTheSameKeyPlacesOneOrder(t *testing.T) {
	api, path := apiWithOrder(t)

	if again := place(api, "Ada", "first").Header.Get("Location"); again != path {
		t.Errorf("the same key gives %s, want %s", again, path)
	}

	for expected, res := range map[int]*orbeltest.Response{
		http.StatusUnprocessableEntity: place(api, "Grace", "first"),
		http.StatusBadRequest:          api.Post("/v1/orders", json.RawMessage(`{"customer":"Ada",`+lines+`}`)),
	} {
		if res.Status != expected {
			t.Errorf("place = %d %s, want %d", res.Status, res.Body, expected)
		}
	}
}

func TestAnOrderIsPlacedWithItsTotalThenShown(t *testing.T) {
	api, path := apiWithOrder(t)
	shown := api.Get(path)
	id := strings.TrimPrefix(path, "/v1/orders/")
	expected := `{"data":{"id":"` + id + `","customer":"Ada",` + lines + `,"status":"placed","total":7100}}`

	if string(shown.Body) != expected || shown.Header.Get("ETag") != `"1"` {
		t.Errorf("GET %s = %s %s, want %s, version 1", path, shown.Body, shown.Header.Get("ETag"), expected)
	}
}

func TestAnOrderIsPaidOnTheVersionThatTheClientRead(t *testing.T) {
	api, path := apiWithOrder(t)
	paid := api.Post(path+"/pay", nil, "If-Match", `"1"`)
	late := api.Post(path+"/cancel", nil, "If-Match", `"1"`)

	if paid.Status != http.StatusOK || !strings.Contains(string(paid.Body), `"status":"paid"`) {
		t.Errorf("pay = %d %s, want 200, paid", paid.Status, paid.Body)
	}

	const reason = `"detail":"the order has changed since you read it"`
	if late.Status != http.StatusPreconditionFailed || !strings.Contains(string(late.Body), reason) {
		t.Errorf("cancel on an old version = %d %s, want 412 and why", late.Status, late.Body)
	}
}

func TestAPaymentAnswersTheVersionThatTheNextChangeSends(t *testing.T) {
	api, path := apiWithOrder(t)
	paid := api.Post(path+"/pay", nil, "If-Match", `"1"`).Header.Get("ETag")

	if read := api.Get(path).Header.Get("ETag"); paid != `"2"` || read != paid {
		t.Errorf("ETag = %s once paid, %s when read, want version 2", paid, read)
	}

	// 409: the version is the last one, and the order is closed.
	if next := api.Post(path+"/cancel", nil, "If-Match", paid); next.Status != http.StatusConflict {
		t.Errorf("cancel on the version of the payment = %d %s, want 409", next.Status, next.Body)
	}
}

func TestAPaidOrderIsNotCancelled(t *testing.T) {
	api, path := apiWithOrder(t)
	api.Post(path+"/pay", nil, "If-Match", `"1"`)

	var refused struct{ Title, Detail string }

	res := api.Post(path+"/cancel", nil, "If-Match", `"2"`)
	if err := json.Unmarshal(res.Body, &refused); err != nil {
		t.Fatal(err)
	}

	isExplained := refused.Title == "The order is closed" && refused.Detail == "The order is already paid."
	if res.Status != http.StatusConflict || !isExplained {
		t.Errorf("cancel = %d %+v, want 409 and why", res.Status, refused)
	}
}

// unknown is the path of an order that nobody placed.
const unknown = "/v1/orders/0195f3a0-0000-7000-8000-000000000001"

func TestAnUnknownOrderIsMissingInTheWordsOfTheDomain(t *testing.T) {
	api, _ := apiWithOrder(t)

	for route, res := range map[string]*orbeltest.Response{
		"show":   api.Get(unknown),
		"pay":    api.Post(unknown+"/pay", nil, "If-Match", `"1"`),
		"cancel": api.Post(unknown+"/cancel", nil, "If-Match", "*"),
	} {
		if res.Status != http.StatusNotFound || !strings.Contains(string(res.Body), `"detail":"no order has this id"`) {
			t.Errorf("%s = %d %s, want 404 and why", route, res.Status, res.Body)
		}
	}
}

func TestAChangeNamesTheVersionThatItReadAndAnOrderThatExists(t *testing.T) {
	api, path := apiWithOrder(t)

	for expected, res := range map[int]*orbeltest.Response{
		http.StatusPreconditionRequired: api.Post(path+"/pay", nil),
		http.StatusNotFound:             api.Post(unknown+"/pay", nil, "If-Match", `"1"`),
		http.StatusPreconditionFailed:   api.Post(path+"/cancel", nil, "If-Match", `"none"`),
		http.StatusOK:                   api.Post(path+"/pay", nil, "If-Match", "*"),
	} {
		if res.Status != expected {
			t.Errorf("the answer = %d %s, want %d", res.Status, res.Body, expected)
		}
	}
}
