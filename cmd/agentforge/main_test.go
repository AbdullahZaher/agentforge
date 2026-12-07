package main

import (
 "bytes"
 "os"
 "path/filepath"
 "testing"
)
func invoke(t *testing.T,dir,cmd string,args ...string)error{
 t.Helper();return run(append([]string{cmd,"--root",dir},args...),new(bytes.Buffer))
}
func TestInstallVerifyIdempotent(t *testing.T){
 dir:=t.TempDir();args:=[]string{"--profiles","go,high","--adapters","generic,codex,claude"}
 if e:=invoke(t,dir,"init",append(args,"--dry-run")...);e!=nil{t.Fatal(e)}
 if _,e:=os.Stat(filepath.Join(dir,lockPath));!os.IsNotExist(e){t.Fatal("dry run wrote files")}
 if e:=invoke(t,dir,"init",args...);e!=nil{t.Fatal(e)}
 before,e:=os.ReadFile(filepath.Join(dir,lockPath));if e!=nil{t.Fatal(e)}
 if e=invoke(t,dir,"sync");e!=nil{t.Fatal(e)}
 after,e:=os.ReadFile(filepath.Join(dir,lockPath));if e!=nil||!bytes.Equal(before,after){t.Fatal("lock changed",e)}
 if e=invoke(t,dir,"verify");e!=nil{t.Fatal(e)}
 for _,p:=range []string{"AGENTS.md","CLAUDE.md",".agents/skills/code-review/SKILL.md",".claude/skills/code-review/SKILL.md",".agentforge/managed/profiles/go.md"}{if _,e=os.Stat(filepath.Join(dir,p));e!=nil{t.Fatal(e)}}
 if _,e=os.Stat(filepath.Join(dir,".agentforge/managed/profiles/rust.md"));!os.IsNotExist(e){t.Fatal("unselected profile installed")}
}
func TestUnmanagedConflict(t *testing.T){
 dir:=t.TempDir();p:=filepath.Join(dir,"AGENTS.md");if e:=os.WriteFile(p,[]byte("local"),0600);e!=nil{t.Fatal(e)}
 if e:=invoke(t,dir,"init");e==nil{t.Fatal("overwrote existing")}
 b,_:=os.ReadFile(p);if string(b)!="local"{t.Fatal("changed local")}
 if _,e:=os.Stat(filepath.Join(dir,".agentforge"));!os.IsNotExist(e){t.Fatal("preflight mutated directory")}
}
func TestDrift(t *testing.T){
 dir:=t.TempDir();if e:=invoke(t,dir,"init");e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"AGENTS.md"),[]byte("changed"),0600);e!=nil{t.Fatal(e)}
 for _,c:=range []string{"verify","update"}{if e:=invoke(t,dir,c);e==nil{t.Fatal("accepted drift",c)}}
}
func TestInvalidProfiles(t *testing.T){
 for _,p:=range []string{"../go","go,go","high,critical","missing"}{if e:=invoke(t,t.TempDir(),"init","--profiles",p);e==nil{t.Fatal("accepted",p)}}
}
func TestSymlink(t *testing.T){
 dir:=t.TempDir();outside:=t.TempDir()
 if e:=os.Symlink(outside,filepath.Join(dir,".agentforge"));e!=nil{t.Skip(e)}
 if e:=invoke(t,dir,"init");e==nil{t.Fatal("accepted symlink")}
 es,e:=os.ReadDir(outside);if e!=nil||len(es)!=0{t.Fatal("wrote outside root",e)}
}
func TestRemovalBlocked(t *testing.T){
 dir:=t.TempDir();if e:=invoke(t,dir,"init","--profiles","go,postgresql");e!=nil{t.Fatal(e)}
 if e:=invoke(t,dir,"update","--profiles","go");e==nil{t.Fatal("accepted removal")}
}
func TestLocalFactsPreserved(t *testing.T){
 dir:=t.TempDir();p:=filepath.Join(dir,"PROJECT.md");if e:=os.WriteFile(p,[]byte("local facts"),0600);e!=nil{t.Fatal(e)}
 if e:=invoke(t,dir,"init");e!=nil{t.Fatal(e)}
 b,_:=os.ReadFile(p);if string(b)!="local facts"{t.Fatal("local facts changed")}
}
