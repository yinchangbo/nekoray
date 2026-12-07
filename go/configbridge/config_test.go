package configbridge

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestNativeConfigIsNotChanged(t *testing.T) {
	src := []byte("{// native options must not be filtered\n \"services\": [], \"endpoints\": []\n}")
	got, err := Decode(src)
	if err != nil || !bytes.Equal(src, got) {
		t.Fatalf("native config changed: %s, %v", got, err)
	}
}

func TestGuiGeneratedMigration(t *testing.T) {
	src, err := os.ReadFile("../../test/generated-legacy-profile.json")
	if err != nil {
		t.Fatal(err)
	}
	actual, err := Decode(src)
	if err != nil {
		t.Fatal(err)
	}
	var got obj
	if err = json.Unmarshal(actual, &got); err != nil {
		t.Fatal(err)
	}
	if got[Marker] != nil || len(array(got["outbounds"])) != 3 {
		t.Fatalf("old runtime fields remain: %s", actual)
	}
	route := object(got["route"])
	rr := array(route["rules"])
	if route["geoip"] != nil || object(rr[0])["action"] != "sniff" || object(rr[1])["action"] != "hijack-dns" || object(rr[2])["action"] != "reject" {
		t.Fatalf("wrong migration: %s", actual)
	}
	dns := object(got["dns"])
	if dns["final"] != "dns-remote" || object(array(dns["servers"])[0])["type"] != "https" || object(array(dns["rules"])[0])["action"] != "predefined" {
		t.Fatalf("wrong DNS migration: %s", actual)
	}
}

func TestLegacyFakeIPAndGeoRules(t *testing.T) {
	actual, err := Decode([]byte(`{"_nekoray_generated":true,"dns":{"fakeip":{"inet4_range":"198.18.0.0/15"},"servers":[{"tag":"fake","address":"fakeip"}]},"inbounds":[{"tag":"tun-in","type":"tun","inet4_address":"172.19.0.1/28"}],"outbounds":[{"tag":"proxy","type":"direct"}],"route":{"rules":[{"geoip":["private","cn"],"outbound":"proxy"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	var got obj
	if err = json.Unmarshal(actual, &got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(actual, []byte("geoip-cn.srs")) || !bytes.Contains(actual, []byte("ip_is_private")) || !bytes.Contains(actual, []byte("198.18.0.0/15")) || !bytes.Contains(actual, []byte("172.19.0.1/28")) {
		t.Fatalf("incomplete migration: %s", actual)
	}
}
