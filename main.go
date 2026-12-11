package main

import (
 "encoding/json"
 "log"
 "net/http"
 "os"
 "time"
)

func handler(version string, fail bool) http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  code:=http.StatusOK
  body:=map[string]string{"status":"ok","version":version}
  switch r.URL.Path {
  case "/", "/healthz":
  case "/api":
   if fail {
    code=http.StatusServiceUnavailable
    body=map[string]string{"error":"simulated application regression","version":version}
   }
  default:
   code=http.StatusNotFound
   body=map[string]string{"error":"not found"}
  }
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Cache-Control","no-store")
  w.WriteHeader(code)
  _=json.NewEncoder(w).Encode(body)
 })
}

func main(){
 port:=os.Getenv("PORT")
 if port=="" { port="8080" }
 version:=os.Getenv("DEMO_VERSION")
 if version=="" { version="v1" }
 srv:=&http.Server{Addr:":"+port, Handler:handler(version,os.Getenv("DEMO_FAIL")=="1"),ReadHeaderTimeout:5*time.Second}
 log.Fatal(srv.ListenAndServe())
}
