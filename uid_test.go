package uid_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gokern/uid"
)

type (
	invoiceTag struct{}
	tokenTag   struct{}

	invoiceID = uid.UUID[invoiceTag]
	tokenID   = uid.UUID[tokenTag]
)

const canonical = "0190a1b2-c3d4-7e5f-8a6b-7c8d9e0f1a2b"

var (
	_ sql.Scanner   = (*invoiceID)(nil)
	_ driver.Valuer = invoiceID{}
)

func TestNew_isVersion7AndUnique(t *testing.T) {
	t.Parallel()

	a, b := uid.New[invoiceTag](), uid.New[invoiceTag]()

	assert.Equal(t, uuid.Version(7), a.UUID().Version())
	assert.Equal(t, uuid.RFC4122, a.UUID().Variant())
	assert.NotEqual(t, a, b)
	assert.False(t, a.IsZero())
}

func TestNew_isTimeOrdered(t *testing.T) {
	t.Parallel()

	ids := make([]invoiceID, 100)
	for i := range ids {
		ids[i] = uid.New[invoiceTag]()
	}

	for i := 1; i < len(ids); i++ {
		assert.LessOrEqual(t, ids[i-1].Compare(ids[i]), 0, "index %d", i)
	}
}

func TestNewRandom_isVersion4(t *testing.T) {
	t.Parallel()

	a, b := uid.NewRandom[tokenTag](), uid.NewRandom[tokenTag]()

	assert.Equal(t, uuid.Version(4), a.UUID().Version())
	assert.NotEqual(t, a, b)
}

func TestFromName_knownVectors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		namespace uuid.UUID
		input     string
		want      string
	}{
		{"dns", uuid.NameSpaceDNS, "www.example.com", "2ed6657d-e927-568b-95e1-2665a8aea6a2"},
		{"dns python.org", uuid.NameSpaceDNS, "python.org", "886313e1-3b8a-5372-9b90-0c9aee199e5d"},
		{
			"url",
			uuid.NameSpaceURL,
			"http://www.example.com/",
			"fcde3c85-2270-590f-9e7c-ee003d65e0e2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := uid.FromName[invoiceTag](tc.namespace, tc.input)

			assert.Equal(t, tc.want, got.String())
			assert.Equal(t, got, uid.FromName[invoiceTag](tc.namespace, tc.input))
			assert.Equal(t, uuid.Version(5), got.UUID().Version())
		})
	}
}

func TestFromName_namespaceChangesResult(t *testing.T) {
	t.Parallel()

	assert.NotEqual(t,
		uid.FromName[invoiceTag](uuid.NameSpaceDNS, "x"),
		uid.FromName[invoiceTag](uuid.NameSpaceURL, "x"))
}

func TestParse_acceptsEverySpelling(t *testing.T) {
	t.Parallel()

	want := uuid.MustParse(canonical)
	spellings := []string{
		canonical,
		strings.ToUpper(canonical),
		strings.ReplaceAll(canonical, "-", ""),
		"urn:uuid:" + canonical,
		"{" + canonical + "}",
	}

	for _, s := range spellings {
		got, err := uid.Parse[invoiceTag](s)

		require.NoError(t, err, s)
		assert.Equal(t, want, got.UUID(), s)
	}
}

func TestParse_rejects(t *testing.T) {
	t.Parallel()

	for _, s := range []string{"", "x", canonical + "0", canonical[:35], strings.Replace(canonical, "a", "g", 1)} {
		got, err := uid.Parse[invoiceTag](s)

		require.ErrorIs(t, err, uid.ErrInvalid, s)
		assert.True(t, got.IsZero())
	}
}

func TestParseCanonical_acceptsOnlyTheCanonicalForm(t *testing.T) {
	t.Parallel()

	got, err := uid.ParseCanonical[invoiceTag](canonical)
	require.NoError(t, err)
	assert.Equal(t, canonical, got.String())

	rejected := []string{
		"",
		strings.ToUpper(canonical),
		"0190A1b2-c3d4-7e5f-8a6b-7c8d9e0f1a2b",
		strings.ReplaceAll(canonical, "-", ""),
		"urn:uuid:" + canonical,
		"{" + canonical + "}",
		canonical + " ",
		" " + canonical,
		"0190a1b2c-3d4-7e5f-8a6b-7c8d9e0f1a2b",
		strings.Replace(canonical, "-", "_", 1),
		strings.Replace(canonical, "a", "g", 1),
	}

	for _, s := range rejected {
		got, err := uid.ParseCanonical[invoiceTag](s)

		require.ErrorIs(t, err, uid.ErrInvalid, s)
		assert.True(t, got.IsZero(), s)
	}
}

func TestParseCanonical_nilUUIDParses(t *testing.T) {
	t.Parallel()

	got, err := uid.ParseCanonical[invoiceTag](uuid.Nil.String())

	require.NoError(t, err)
	assert.True(t, got.IsZero())
}

func TestErrInvalid_doesNotEchoInput(t *testing.T) {
	t.Parallel()

	const secret = "s3cr3t-looking-input"

	_, err := uid.Parse[invoiceTag](secret)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), secret)

	_, err = uid.ParseCanonical[invoiceTag](secret)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), secret)

	var id invoiceID

	err = id.UnmarshalText([]byte(secret))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), secret)
}

func TestZeroValue(t *testing.T) {
	t.Parallel()

	var id invoiceID

	assert.True(t, id.IsZero())
	assert.Equal(t, uuid.Nil.String(), id.String())
	assert.Equal(t, uuid.Nil, id.UUID())
	assert.False(t, uid.From[invoiceTag](uuid.MustParse(canonical)).IsZero())
}

func TestCompare(t *testing.T) {
	t.Parallel()

	low := uid.From[invoiceTag](uuid.MustParse("00000000-0000-0000-0000-000000000001"))
	high := uid.From[invoiceTag](uuid.MustParse("00000000-0000-0000-0000-000000000002"))

	assert.Equal(t, -1, low.Compare(high))
	assert.Equal(t, 1, high.Compare(low))
	same := low
	assert.Equal(t, 0, low.Compare(same))
}

func TestJSON_isAStringNotAnArray(t *testing.T) {
	t.Parallel()

	type payload struct {
		ID   invoiceID            `json:"id"`
		Ptr  *invoiceID           `json:"ptr"`
		Map  map[invoiceID]string `json:"map"`
		List []tokenID            `json:"list"`
	}

	id := uid.From[invoiceTag](uuid.MustParse(canonical))
	input := payload{
		ID:   id,
		Ptr:  &id,
		Map:  map[invoiceID]string{id: "x"},
		List: []tokenID{uid.From[tokenTag](uuid.MustParse(canonical))},
	}

	raw, err := json.Marshal(input)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{"id":"`+canonical+`","ptr":"`+canonical+`","map":{"`+canonical+`":"x"},"list":["`+canonical+`"]}`,
		string(raw),
	)

	var out payload

	require.NoError(t, json.Unmarshal(raw, &out))
	assert.Equal(t, input.ID, out.ID)
	assert.Equal(t, input.Ptr, out.Ptr)
	assert.Equal(t, input.Map, out.Map)
	assert.Equal(t, input.List, out.List)
}

func TestJSON_nullAndBadInput(t *testing.T) {
	t.Parallel()

	type payload struct {
		ID  invoiceID  `json:"id"`
		Ptr *invoiceID `json:"ptr"`
	}

	out := payload{ID: uid.New[invoiceTag]()}
	keep := out.ID

	require.NoError(t, json.Unmarshal([]byte(`{"id":null,"ptr":null}`), &out))
	assert.Equal(t, keep, out.ID, "null leaves the value unchanged")
	assert.Nil(t, out.Ptr)

	require.Error(t, json.Unmarshal([]byte(`{"id":"nope"}`), &out))
	assert.Equal(t, keep, out.ID, "a failed decode leaves the value unchanged")

	require.Error(t, json.Unmarshal([]byte(`{"id":[1,2,3]}`), &out))
}

func TestUnmarshalText_isLenientLikeParse(t *testing.T) {
	t.Parallel()

	var id invoiceID

	require.NoError(t, id.UnmarshalText([]byte(strings.ToUpper(canonical))))
	assert.Equal(t, canonical, id.String())
}

func TestValue(t *testing.T) {
	t.Parallel()

	id := uid.From[invoiceTag](uuid.MustParse(canonical))

	got, err := id.Value()

	require.NoError(t, err)
	assert.Equal(t, canonical, got)

	zero, err := invoiceID{}.Value()

	require.NoError(t, err)
	assert.Equal(t, uuid.Nil.String(), zero)
}

func TestScan(t *testing.T) {
	t.Parallel()

	want := uuid.MustParse(canonical)

	tests := []struct {
		name string
		src  any
	}{
		{"string", canonical},
		{"text bytes", []byte(canonical)},
		{"raw bytes", want[:]},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var id invoiceID

			require.NoError(t, id.Scan(tc.src))
			assert.Equal(t, want, id.UUID())
		})
	}
}

func TestScan_nilSetsTheNilUUID(t *testing.T) {
	t.Parallel()

	id := uid.New[invoiceTag]()

	require.NoError(t, id.Scan(nil))
	assert.True(t, id.IsZero())
}

func TestScan_rejectsOtherSources(t *testing.T) {
	t.Parallel()

	for _, src := range []any{42, 1.5, true, "", "nope", []byte("nope")} {
		got := uid.New[invoiceTag]()
		keep := got

		err := got.Scan(src)

		require.ErrorIs(t, err, uid.ErrInvalid, "%v", src)
		assert.Equal(t, keep, got, "a failed scan leaves the value unchanged: %v", src)
	}
}

func TestDistinctTagsAreDistinctTypes(t *testing.T) {
	t.Parallel()

	// Compile-time property: the two conversions below are the only way across.
	inv := uid.New[invoiceTag]()
	tok := uid.From[tokenTag](inv.UUID())

	assert.Equal(t, inv.String(), tok.String())
}
