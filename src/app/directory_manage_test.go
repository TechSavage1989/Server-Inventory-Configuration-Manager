package main

import (
	"strings"
	"testing"
	"time"
)

const dxManageSampleAD = `{"server":"dc01.corp.example.com","forest":"corp.example.com","domain":"corp.example.com","domainDn":"DC=corp,DC=example,DC=com","forestLevel":7,"domainLevel":7,
"dcs":[{"name":"DC01","gc":true}],
"ous":[{"dn":"OU=Servers,DC=corp,DC=example,DC=com","name":"Servers","gpLinks":[{"id":"{6AC1786C-016F-11D2-945F-00C04FB98401}","order":1}]}],
"gpos":[{"name":"Server Baseline","id":"{6AC1786C-016F-11D2-945F-00C04FB98401}"}]}`

func TestDirectoryTreeActionsAreCheckedBeforeAnyPreview(t *testing.T) {
	res := dxResult{AD: &dxAD{Domain: "corp.example.com", DomainDN: "DC=corp,DC=example,DC=com", GPOs: []dxGPO{{Name: "Server Baseline", ID: "{6AC1786C-016F-11D2-945F-00C04FB98401}"}}}}
	ou := "OU=Servers,DC=corp,DC=example,DC=com"
	guid := "{6ac1786c-016f-11d2-945f-00c04fb98401}"
	o, req, err := dxManageOffer(res, dxActEnforce+":"+ou, []string{guid})
	if err != nil || req.Kind != dxActEnforce || req.Target != ou || req.Items[0] != strings.ToUpper(guid) || !strings.Contains(o.Title, "Server Baseline") {
		t.Fatalf("enforce: %+v %+v %v", o, req, err)
	}
	bad := []struct {
		fix   string
		items []string
	}{
		{dxActEnforce + ":OU=Servers,DC=other,DC=com", []string{guid}},
		{dxActEnforce + ":" + ou, []string{"not-a-guid"}},
		{dxActEnforce + ":" + ou, nil},
		{dxActBlock + ":" + ou, []string{"x"}},
		{dxActMove + ":CN=Jo,OU=Staff,DC=corp,DC=example,DC=com", []string{"OU=Elsewhere,DC=evil,DC=com"}},
		{dxActMove + ":" + ou, []string{"OU=Sub," + ou}},
		{dxActNewOU + ":" + ou, []string{"bad,name"}},
		{dxActNewOU + ":" + ou, []string{strings.Repeat("x", 65)}},
		{dxActDisable + ":CN=Jo\nX,DC=corp,DC=example,DC=com", nil},
		{dxActDismountDB + ":DB1", nil},
		{"unknown:" + ou, nil},
	}
	for _, b := range bad {
		if _, _, err := dxManageOffer(res, b.fix, b.items); err == nil {
			t.Errorf("%s %v was accepted", b.fix, b.items)
		}
	}
	ex := dxResult{Exchange: &dxExchange{Databases: []dxDatabase{{Name: "DB1", Mounted: true}}}}
	o, req, err = dxManageOffer(ex, dxActDismountDB+":db1", nil)
	if err != nil || req.Target != "DB1" || !strings.Contains(o.Say, "stops working") {
		t.Fatalf("dismount: %+v %v", o, err)
	}
	if _, _, err := dxManageOffer(ex, dxActDismountDB+":DB9", nil); err == nil {
		t.Fatal("a database the read did not list was accepted")
	}
	if dxCheckUndoRequest(dxFixRequest{Kind: dxActLinkSet, Target: ou, Items: []string{"]bad[", ""}}) == nil {
		t.Fatal("a broken gPLink undo was accepted")
	}
	if dxCheckUndoRequest(dxFixRequest{Kind: dxActMove, Target: ou, Items: []string{"OU=A,DC=corp,DC=example,DC=com"}}) != nil {
		t.Fatal("a move back was refused")
	}
}

func TestDirectoryTreeActionPreviewApplyRecordAndUndo(t *testing.T) {
	r, exec, id := dxFixRunner(t, dxManageSampleAD)
	ou := "OU=Servers,DC=corp,DC=example,DC=com"
	fix := dxActEnforce + ":" + ou
	guid := "{6AC1786C-016F-11D2-945F-00C04FB98401}"
	pv, err := r.FixPreview(id, fix, []string{guid})
	if err != nil || len(pv.Changes) != 1 || pv.Confirm != "corp.example.com" || !strings.Contains(pv.Title, "Enforce Server Baseline") {
		t.Fatalf("preview: %+v %v", pv, err)
	}
	if err := r.FixApply(id, fix, "corp.example.com"); err != nil {
		t.Fatal(err)
	}
	var changes []dxChangeView
	for i := 0; i < 300; i++ {
		if changes = r.Changes(id); len(changes) == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(changes) != 1 || !changes[0].CanUndo || !strings.HasSuffix(changes[0].ID, "-gplinkenforce") {
		t.Fatalf("changes: %+v", changes)
	}
	dxWaitState(t, r, id, "done")
	upv, err := r.FixPreview(id, "undo:"+changes[0].ID, nil)
	if err != nil || !strings.HasPrefix(upv.Title, "Put back: Enforce") {
		t.Fatalf("undo preview: %+v %v", upv, err)
	}
	last := exec.fixes[len(exec.fixes)-1]
	if last.Kind != dxActLinkSet || last.Target != ou || len(last.Items) != 2 {
		t.Fatalf("undo request: %+v", last)
	}
	// A new OU cannot be undone: nothing is deleted.
	if _, err := r.FixPreview(id, dxActNewOU+":"+ou, []string{"Clinic"}); err != nil {
		t.Fatal(err)
	}
	if err := r.FixApply(id, dxActNewOU+":"+ou, "corp.example.com"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 300; i++ {
		if c := r.Changes(id); len(c) == 2 {
			for _, x := range c {
				if strings.HasSuffix(x.ID, "-newou") && x.CanUndo {
					t.Fatal("a new OU offered undo")
				}
			}
			// The read after the apply writes into the temp folder; let it end.
			dxWaitState(t, r, id, "done")
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("the new OU was not recorded: %+v", r.Changes(id))
}
