package sdk

import (
	"encoding/json"
	"testing"
)

func TestOfflineTaskListRespUnmarshalFractionalPercentDone(t *testing.T) {
	var resp OfflineTaskListResp
	err := json.Unmarshal([]byte(`{"page":1,"page_count":1,"count":2,"tasks":[
		{"info_hash":"a","percentDone":100,"status":2},
		{"info_hash":"b","percentDone":3.5,"status":-1}
	]}`), &resp)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Tasks) != 2 {
		t.Fatalf("unexpected tasks: %+v", resp.Tasks)
	}
	if resp.Tasks[0].PercentDone != 100 || resp.Tasks[1].PercentDone != 3.5 {
		t.Fatalf("unexpected percentDone: %v, %v", resp.Tasks[0].PercentDone, resp.Tasks[1].PercentDone)
	}
}
