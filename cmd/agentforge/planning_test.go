package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func taskExample(id,role,status string,write,depends []string)task {
	return task{ID:id,Role:role,Status:status,Risk:"high",Write:write,DependsOn:depends,Acceptance:[]string{"verified acceptance"}}
}
func TestPlanDependenciesAndOverlap(t *testing.T){
	r:=registry{Schema:1,MaxParallel:4,Tasks:[]task{
		taskExample("T1","A04","READY",[]string{"src/api"},nil),
		taskExample("T2","A04","READY",[]string{"SRC/API/handler.go"},nil),
		taskExample("T3","A06","READY",[]string{"tests"},nil),
		taskExample("T4","A11","READY",nil,[]string{"T1"}),
	}}
	p,err:=planRegistry(r)
	if err!=nil||!slices.Equal(p.Batch,[]string{"T1","T3"})||!slices.Equal(p.Waiting,[]string{"T4"})||!slices.Equal(p.Conflicts,[]string{"T2"}){t.Fatalf("%+v %v",p,err)}
}
func TestPlanRejectsUnsafe(t *testing.T){
	cases:=[][]task{
		{taskExample("T1","A04","READY",nil,[]string{"T2"}),taskExample("T2","A06","READY",nil,[]string{"T1"})},
		{taskExample("T1","A11","READY",[]string{"src"},nil)},
		{taskExample("T1","A04","READY",[]string{"../outside"},nil)},
		{taskExample("T1","A04","READY",[]string{".git/config"},nil)},
		{taskExample("T1","A04","IN_PROGRESS",[]string{"src"},nil),taskExample("T2","A06","IN_PROGRESS",[]string{"src/test"},nil)},
		{taskExample("T1","A04","DONE",nil,[]string{"MISSING"})},
	}
	for i,c:=range cases{if _,err:=planRegistry(registry{Schema:1,MaxParallel:4,Tasks:c});err==nil{t.Fatalf("accepted case %d",i)}}
}
func TestStrictJSON(t *testing.T){
	for _,b:=range []string{`{"schema":1,"Schema":2}`,`{"schema":1,"schema":2}`,`{"schema":1}{}`,`{"unknown":1}`,`{"tasks":[{"id":"T","ID":"U"}]}`}{
		var r registry;if err:=decodeStrict([]byte(b),&r);err==nil{t.Fatalf("accepted %s",b)}
	}
}
func TestCompatibleUpgrade(t *testing.T){
	dir:=t.TempDir();if err:=invoke(t,dir,"init","--profiles","go,high","--adapters","codex,claude");err!=nil{t.Fatal(err)}
	p:=filepath.Join(dir,lockPath);b,err:=os.ReadFile(p);if err!=nil{t.Fatal(err)}
	var l lock;if err=json.Unmarshal(b,&l);err!=nil{t.Fatal(err)}
	l.Version="0.1.0-dev.2";b,err=json.Marshal(l);if err!=nil{t.Fatal(err)}
	if err=os.WriteFile(p,b,0600);err!=nil{t.Fatal(err)}
	if err=invoke(t,dir,"update","--dry-run");err!=nil{t.Fatal(err)}
	after,err:=os.ReadFile(p);if err!=nil||string(after)!=string(b){t.Fatal("preview changed lock",err)}
	if err=invoke(t,dir,"update");err!=nil{t.Fatal(err)}
	after,err=os.ReadFile(p);if err!=nil||!strings.Contains(string(after),"0.1.0-dev.3"){t.Fatal("version not upgraded",err)}
	if err=invoke(t,dir,"verify");err!=nil{t.Fatal(err)}
}
func TestContextAndPlanCommands(t *testing.T){
	dir:=t.TempDir();if err:=invoke(t,dir,"init");err!=nil{t.Fatal(err)}
	if err:=invoke(t,dir,"context","--role","A03");err!=nil{t.Fatal(err)}
	if err:=invoke(t,dir,"context","--role","UNKNOWN");err==nil{t.Fatal("accepted unknown role")}
	b,err:=json.Marshal(registry{Schema:1,MaxParallel:2,Tasks:[]task{taskExample("T1","A04","READY",[]string{"src"},nil)}});if err!=nil{t.Fatal(err)}
	if err=os.WriteFile(filepath.Join(dir,"tasks.json"),b,0600);err!=nil{t.Fatal(err)}
	if err=invoke(t,dir,"plan","--tasks","tasks.json");err!=nil{t.Fatal(err)}
}
