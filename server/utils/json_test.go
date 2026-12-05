package utils

import (
	"fmt"
	"testing"
)

func TestGetJSONKeys(t *testing.T) {
	var jsonStr = `
	{
		"Name": "test",
		"TableName": "test",
		"TemplateID": "test",
		"TemplateInfo": "test",
		"Limit": 0
}`
	keys, err := GetJSONKeys(jsonStr)
	if err != nil {
		t.Fatalf("GetJSONKeys failed: keys=%v err=%v", keys, err)
		return
	}
	if len(keys) != 5 {
		t.Fatalf("GetJSONKeys failed: keys=%v err=%v", keys, err)
		return
	}
	if keys[0] != "Name" {
		t.Fatalf("GetJSONKeys failed: keys=%v err=%v", keys, err)

		return
	}
	if keys[1] != "TableName" {
		t.Fatalf("GetJSONKeys failed: keys=%v err=%v", keys, err)

		return
	}
	if keys[2] != "TemplateID" {
		t.Fatalf("GetJSONKeys failed: keys=%v err=%v", keys, err)

		return
	}
	if keys[3] != "TemplateInfo" {
		t.Fatalf("GetJSONKeys failed: keys=%v err=%v", keys, err)

		return
	}
	if keys[4] != "Limit" {
		t.Fatalf("GetJSONKeys failed: keys=%v err=%v", keys, err)

		return
	}

	fmt.Println(keys)
}
