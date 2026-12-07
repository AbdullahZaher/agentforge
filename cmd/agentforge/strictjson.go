package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
 "unicode"
)

// Reject duplicate object names (including case aliases), deep nesting,
// invalid UTF-8, unknown struct fields and trailing data.
func decodeStrict(b []byte, dst any) error {
	if !utf8.Valid(b) { return errors.New("invalid UTF-8") }
	d:=json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var walk func(int) error
	walk=func(depth int) error {
		if depth>64{return errors.New("JSON nesting exceeds limit")}
		t,err:=d.Token();if err!=nil{return err}
		switch t {
		case json.Delim('{'):
			seen:=map[string]bool{}
			for d.More(){
				key,err:=d.Token();if err!=nil{return err}
				s,ok:=key.(string);if !ok{return errors.New("expected object key")}
				k:=strings.Map(func(r rune) rune { min:=r;for q:=unicode.SimpleFold(r);q!=r;q=unicode.SimpleFold(q){if q<min{min=q}};return min },s)
				if seen[k]{return fmt.Errorf("duplicate JSON key %q",s)}
				seen[k]=true
				if err=walk(depth+1);err!=nil{return err}
			}
			_,err=d.Token();return err
		case json.Delim('['):
			for d.More(){if err=walk(depth+1);err!=nil{return err}}
			_,err=d.Token();return err
		case json.Delim('}'),json.Delim(']'):return errors.New("unexpected closing delimiter")
		default:return nil
		}
	}
	if err:=walk(0);err!=nil{return err}
	if _,err:=d.Token();err!=io.EOF{return errors.New("trailing JSON data")}
	d=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields()
	return d.Decode(dst)
}
