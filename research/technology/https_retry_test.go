package probes

import (
 "context"
 "crypto/tls"
 "errors"
 "io"
 "net/http"
 "net/http/httptest"
 "sync/atomic"
 "testing"
 "time"
)

func TestHTTPSFreshTransportFault(t *testing.T) {
 for _,method:=range []string{"GET","POST"} {t.Run(method,func(t *testing.T){
 var calls atomic.Int32
 var times [2]atomic.Int64
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 n:=calls.Add(1); if n<=2{times[n-1].Store(time.Now().UnixNano())}
 if n==1 {c,_,e:=w.(http.Hijacker).Hijack();if e==nil{c.Close()};return}
 io.WriteString(w,"ok")
 }));defer server.Close()
 tr:=server.Client().Transport.(*http.Transport).Clone()
 tr.DisableKeepAlives=true
 tr.ForceAttemptHTTP2=false
 tr.TLSNextProto=map[string]func(string,*tls.Conn)http.RoundTripper{}
 defer tr.CloseIdleConnections()
 cl:=&http.Client{Transport:tr,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 g:=newGate(50*time.Millisecond)
 for i:=0;i<2;i++ {e:=g.run(ctx,func()error{
 req,e:=http.NewRequestWithContext(ctx,method,server.URL,nil);if e!=nil{return e}
 resp,e:=cl.Do(req);if e!=nil{return e};defer resp.Body.Close();_,e=io.Copy(io.Discard,resp.Body);return e
 });if i==0 && e==nil{t.Fatal("fault not observed")};if i==1 && e!=nil{t.Fatal(e)};if calls.Load()!=int32(i+1){t.Fatalf("wire requests=%d",calls.Load())}}
 // All handlers completed or closed their connection; no later writer is expected.
 if time.Duration(times[1].Load()-times[0].Load())<g.interval{t.Fatal("interval violated")}
 t.Logf("wire requests=%d interval=%s",calls.Load(),time.Duration(times[1].Load()-times[0].Load()))
 })}
}

func TestHTTPSRedirectDoesNotForwardSecrets(t *testing.T){
 var forwarded atomic.Int32
 target:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){forwarded.Add(1)}));defer target.Close()
 origin:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.Header.Get("Authorization")!="Bearer test-only"{t.Error("missing test authorization")}
 http.Redirect(w,r,target.URL,http.StatusTemporaryRedirect)
 }));defer origin.Close()
 cl:=origin.Client();cl.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 req,e:=http.NewRequest("GET",origin.URL,nil);if e!=nil{t.Fatal(e)};req.Header.Set("Authorization","Bearer test-only")
 resp,e:=cl.Do(req);if e!=nil{t.Fatal(e)};resp.Body.Close()
 if resp.StatusCode!=307 || forwarded.Load()!=0{t.Fatal("unexpected redirect dispatch")}
}

func TestGateCancelDuringCooldown(t *testing.T){
 g:=newGate(time.Second)
 if e:=g.run(context.Background(),func()error{return nil});e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Millisecond);defer cancel()
 e:=g.run(ctx,func()error{t.Error("canceled attempt dispatched");return nil})
 if !errors.Is(e,context.DeadlineExceeded){t.Fatalf("error=%v",e)}
}
