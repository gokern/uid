package uid_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/gokern/uid"
)

type (
	customerTag struct{}

	// CustomerID cannot be passed where an InvoiceID is expected.
	CustomerID = uid.UUID[customerTag]
)

func Example() {
	type Invoice struct {
		ID       uid.UUID[invoiceTag] `json:"id"`
		Customer CustomerID           `json:"customer"`
	}

	inv := Invoice{
		ID:       uid.From[invoiceTag](uuid.MustParse("0190a1b2-c3d4-7e5f-8a6b-7c8d9e0f1a2b")),
		Customer: uid.New[customerTag](),
	}

	raw, err := json.Marshal(inv.ID)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(raw))
	fmt.Println(inv.Customer.IsZero())
	// Output:
	// "0190a1b2-c3d4-7e5f-8a6b-7c8d9e0f1a2b"
	// false
}

func ExampleFromName() {
	// Derive an id from a stable name: the same name always gives the same id.
	namespace := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

	fmt.Println(uid.FromName[customerTag](namespace, "www.example.com"))
	// Output: 2ed6657d-e927-568b-95e1-2665a8aea6a2
}

func ExampleParseCanonical() {
	_, err := uid.ParseCanonical[customerTag]("0190A1B2-C3D4-7E5F-8A6B-7C8D9E0F1A2B")

	fmt.Println(errors.Is(err, uid.ErrInvalid))

	id, err := uid.ParseCanonical[customerTag]("0190a1b2-c3d4-7e5f-8a6b-7c8d9e0f1a2b")

	fmt.Println(id, err)
	// Output:
	// true
	// 0190a1b2-c3d4-7e5f-8a6b-7c8d9e0f1a2b <nil>
}
