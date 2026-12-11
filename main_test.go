package main

import("net/http";"net/http/httptest";"testing")

func TestContract(t *testing.T){
 for _,c:=range []struct{path string; fail bool; code int}{{"/api",false,200},{"/healthz",true,200},{"/api",true,503},{"/missing",false,404}}{
  rec:=httptest.NewRecorder()
  handler("v2",c.fail).ServeHTTP(rec,httptest.NewRequest(http.MethodGet,c.path,nil))
  if rec.Code!=c.code {t.Fatalf("%s fail=%v: got %d, want %d",c.path,c.fail,rec.Code,c.code)}
 }
}
