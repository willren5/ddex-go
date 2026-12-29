package ddex

import (
	"bytes"
	"encoding/xml"
	"testing"

	ernv383 "github.com/alecsavvy/ddex-go/gen/ddex/ern/v383"
	ernv43 "github.com/alecsavvy/ddex-go/gen/ddex/ern/v43"
	ernv432 "github.com/alecsavvy/ddex-go/gen/ddex/ern/v432"
	meadv11 "github.com/alecsavvy/ddex-go/gen/ddex/mead/v11"
	piev10 "github.com/alecsavvy/ddex-go/gen/ddex/pie/v10"
)

func TestMarshalRootNamespace(t *testing.T) {
	for _, tc := range []struct {
		message any
		space   string
		local   string
	}{
		{&NewReleaseMessageV383{}, ernv383.Namespace, "NewReleaseMessage"},
		{&PurgeReleaseMessageV383{}, ernv383.Namespace, "PurgeReleaseMessage"},
		{&NewReleaseMessageV43{}, ernv43.Namespace, "NewReleaseMessage"},
		{&PurgeReleaseMessageV43{}, ernv43.Namespace, "PurgeReleaseMessage"},
		{&NewReleaseMessageV432{}, ernv432.Namespace, "NewReleaseMessage"},
		{&PurgeReleaseMessageV432{}, ernv432.Namespace, "PurgeReleaseMessage"},
		{&MeadMessageV11{}, meadv11.Namespace, "MeadMessage"},
		{&PieMessageV10{}, piev10.Namespace, "PieMessage"},
		{&PieRequestMessageV10{}, piev10.Namespace, "PieRequestMessage"},
	} {
		data, err := xml.Marshal(tc.message)
		if err != nil {
			t.Fatal(err)
		}
		token, err := xml.NewDecoder(bytes.NewReader(data)).Token()
		if err != nil {
			t.Fatal(err)
		}
		want := xml.Name{Space: tc.space, Local: tc.local}
		if got := token.(xml.StartElement).Name; got != want {
			t.Errorf("%T root = %+v, want %+v", tc.message, got, want)
		}
	}
}
