//go:build !offline

package netactuate

import (
	"os"
	"strconv"
	"testing"
	"time"
)

type testConfig struct {
	key    string
	domain string
}

func testCredentials(t *testing.T) testConfig {
	t.Helper()

	key := os.Getenv("NETACTUATE_API_KEY")
	if key == "" || key == "your-api-key" {
		t.Fatal("error getting api key")
	}

	domain := os.Getenv("TEST_DOMAIN")
	if domain == "" || domain == "example.com" {
		t.Fatal("error getting domain")
	}

	return testConfig{key: key, domain: domain}
}

func TestGetZoneID(t *testing.T) {
	t.Parallel()

	cfg := testCredentials(t)

	type args struct {
		domainName string
		apiKey     string
	}

	tests := []struct {
		name    string
		args    args
		want    int
		wantErr bool
	}{
		{
			name:    cfg.domain,
			args:    args{domainName: cfg.domain, apiKey: cfg.key},
			want:    296650,
			wantErr: false,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := GetZoneID(testCase.args.domainName, testCase.args.apiKey)
			if (err != nil) != testCase.wantErr {
				t.Errorf("GetZoneID() error = %v, wantErr %v", err, testCase.wantErr)

				return
			}

			if got != testCase.want {
				t.Errorf("GetZoneID() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestDNSRecordPost(t *testing.T) {
	t.Parallel()

	cfg := testCredentials(t)

	type args struct {
		apiKey        string
		domainName    string
		recordType    string
		recordName    string
		recordContent string
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "create record",
			args: args{
				apiKey:        cfg.key,
				domainName:    cfg.domain,
				recordType:    "A",
				recordName:    "test" + strconv.FormatInt(time.Now().Unix(), 10),
				recordContent: "1.1.1.1",
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := DNSRecordPost(
				testCase.args.apiKey,
				testCase.args.domainName,
				testCase.args.recordType,
				testCase.args.recordName,
				testCase.args.recordContent,
			)

			if (err != nil) != testCase.wantErr {
				t.Errorf("DNSRecordPost() error = %v, wantErr %v", err, testCase.wantErr)
			}
		})
	}
}

func TestDNSRecordsGet(t *testing.T) {
	t.Parallel()

	cfg := testCredentials(t)

	type args struct {
		apiKey     string
		domainName string
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "list records",
			args: args{
				apiKey:     cfg.key,
				domainName: cfg.domain,
			},
			wantErr: false,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := DNSRecordsGet(testCase.args.apiKey, testCase.args.domainName)
			if (err != nil) != testCase.wantErr {
				t.Errorf("DNSRecordsGet() error = %v, wantErr %v", err, testCase.wantErr)

				return
			}
		})
	}
}

func TestDNSRecordDelete(t *testing.T) {
	t.Parallel()

	cfg := testCredentials(t)

	if cfg.domain == "example.com." || cfg.domain == "example.coM." {
		t.Fatal("error getting domain")
	}

	testRecordID := os.Getenv("TEST_RECORD_ID")
	if testRecordID == "" || testRecordID == "123456" {
		t.Fatal("error getting test record ID")
	}

	testRecordIDInt64, err := strconv.ParseInt(testRecordID, 10, 64)
	if err != nil {
		t.Fatal("error getting test record ID")
	}

	type args struct {
		apiKey   string
		recordID int
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "delete record",
			args: args{
				apiKey:   cfg.key,
				recordID: int(testRecordIDInt64),
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := DNSRecordDelete(testCase.args.apiKey, testCase.args.recordID)
			if (err != nil) != testCase.wantErr {
				t.Errorf("DNSRecordDelete() error = %v, wantErr %v", err, testCase.wantErr)
			}
		})
	}
}
