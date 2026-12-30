package probes

import (
 "context"
 "errors"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "sync"
 "sync/atomic"
 "testing"
 "time"
 "golang.org/x/net/http2"
 "golang.org/x/time/rate"
 "google.golang.org/grpc"
 "google.golang.org/grpc/credentials/insecure"
 "google.golang.org/grpc/health"
 hp "google.golang.org/grpc/health/grpc_health_v1"
 "google.golang.org/grpc/stats"
)

type attemptStats struct { begins, transparent atomic.Int32 }
func (s *attemptStats) TagRPC(ctx context.Context, _ *stats.RPCTagInfo) context.Context { return ctx }
func (s *attemptStats) HandleRPC(_ context.Context, x stats.RPCStats) { if b,ok:=x.(*stats.Begin);ok { s.begins.Add(1); if b.IsTransparentRetryAttempt { s.transparent.Add(1) } } }
func (*attemptStats) TagConn(ctx context.Context,_ *stats.ConnTagInfo) context.Context { return ctx }
func (*attemptStats) HandleConn(context.Context,stats.ConnStats) {}

func TestGRPCRefusedStream(t *testing.T) {
 // HTTP/2 server explicitly refuses the first RPC before application processing.
 // Subsequent streams are refused as well; stats count all attempted RPCs.
 ln,err:=net.Listen("tcp","127.0.0.1:0"); if err!=nil { t.Fatal(err) }; defer ln.Close()
 var streams atomic.Int32
 done:=make(chan struct{})
 go func(){ defer close(done); c,e:=ln.Accept(); if e!=nil{return}; defer c.Close(); c.SetDeadline(time.Now().Add(4*time.Second))
  pre:=make([]byte,len(http2.ClientPreface)); if _,e=io.ReadFull(c,pre);e!=nil{return}
  f:=http2.NewFramer(c,c); if f.WriteSettings()!=nil{return}
  for { frame,e:=f.ReadFrame();if e!=nil{return};switch x:=frame.(type){
  case *http2.SettingsFrame: if !x.IsAck(){if f.WriteSettingsAck()!=nil{return}}
  case *http2.HeadersFrame: streams.Add(1);if f.WriteRSTStream(x.StreamID,http2.ErrCodeRefusedStream)!=nil{return}
  case *http2.PingFrame: if !x.IsAck(){if f.WritePing(true,x.Data)!=nil{return}}
  } }
 }()
 s:=new(attemptStats)
 cc,e:=grpc.NewClient("passthrough:///"+ln.Addr().String(),grpc.WithTransportCredentials(insecure.NewCredentials()),grpc.WithDisableRetry(),grpc.WithStatsHandler(s)); if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 _,e=hp.NewHealthClient(cc).Check(ctx,&hp.HealthCheckRequest{})
 cc.Close();ln.Close();<-done
 if e==nil{t.Fatal("expected refused stream failure")}
 t.Logf("logical calls=1 stats begins=%d transparent=%d wire streams=%d error=%v",s.begins.Load(),s.transparent.Load(),streams.Load(),e)
 if streams.Load()==0 {t.Fatal("fault injection did not reach server")}
 if s.transparent.Load()==0 || streams.Load()<2 {t.Fatal("transparent wire retry not reproduced; inspect pinned transport")}
}

func TestHTTPConnectionDrop(t *testing.T) {
 for _,keep:=range []bool{true,false} { t.Run(map[bool]string{true:"reuse",false:"fresh"}[keep],func(t *testing.T){
 var calls atomic.Int32
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 n:=calls.Add(1)
 if n==2 { c,_,e:=w.(http.Hijacker).Hijack();if e==nil{c.Close()};return }
 io.WriteString(w,"ok")
 }));defer server.Close()
 tr:=&http.Transport{DisableKeepAlives:!keep};defer tr.CloseIdleConnections()
 cl:=&http.Client{Transport:tr,Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 for i:=0;i<2;i++ { resp,e:=cl.Get(server.URL);if e!=nil{if i==0{t.Fatal(e)};t.Logf("second call error: %v",e);continue};io.Copy(io.Discard,resp.Body);resp.Body.Close() }
 t.Logf("logical calls=2 server requests=%d",calls.Load())
 if keep && calls.Load()!=3 {t.Fatal("expected replay on reused connection")}
 if !keep && calls.Load()!=2 {t.Fatal("unexpected replay on fresh connection")}
 }) }
}

// Conservative candidate: one shared permit plus serialization through completion,
// then a minimum cooldown. No claim about remote receipt time or hidden attempts.
type gate struct { token chan struct{}; limiter *rate.Limiter; interval time.Duration; next time.Time }
func newGate(d time.Duration)*gate {g:=&gate{token:make(chan struct{},1),limiter:rate.NewLimiter(rate.Every(d),1),interval:d};g.token<-struct{}{};return g}
func(g *gate) run(ctx context.Context,f func()error)error {
 select{case <-ctx.Done():return ctx.Err();case <-g.token:}
 defer func(){g.token<-struct{}{}}()
 if d:=time.Until(g.next);d>0{timer:=time.NewTimer(d);defer timer.Stop();select{case <-ctx.Done():return ctx.Err();case <-timer.C:}}
 if e:=g.limiter.Wait(ctx);e!=nil{return e};if e:=ctx.Err();e!=nil{return e}
 defer func(){g.next=time.Now().Add(g.interval)}()
 return f()
}
func TestSharedGateGRPC(t *testing.T){
 ln,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 var mu sync.Mutex;var times []time.Time
 srv:=grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context,req any,info *grpc.UnaryServerInfo,h grpc.UnaryHandler)(any,error){mu.Lock();times=append(times,time.Now());mu.Unlock();return h(ctx,req)}))
 hp.RegisterHealthServer(srv,health.NewServer());go srv.Serve(ln);defer srv.Stop()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 g:=newGate(50*time.Millisecond)
 var wg sync.WaitGroup;errs:=make(chan error,4)
 for i:=0;i<4;i++{cc,e:=grpc.NewClient("passthrough:///"+ln.Addr().String(),grpc.WithTransportCredentials(insecure.NewCredentials()),grpc.WithDisableRetry());if e!=nil{t.Fatal(e)};defer cc.Close();wg.Add(1);go func(){defer wg.Done();errs<-g.run(ctx,func()error{_,e:=hp.NewHealthClient(cc).Check(ctx,&hp.HealthCheckRequest{});return e})}()}
 wg.Wait();close(errs);for e:=range errs{if e!=nil{t.Fatal(e)}}
 mu.Lock();defer mu.Unlock();if len(times)!=4{t.Fatalf("calls=%d",len(times))};for i:=1;i<len(times);i++{d:=times[i].Sub(times[i-1]);t.Logf("server interval=%s",d);if d<g.interval{t.Fatal("interval violated")}}
 canceled,stop:=context.WithCancel(ctx);stop();if e:=g.run(canceled,func()error{t.Error("canceled call dispatched");return nil});!errors.Is(e,context.Canceled){t.Fatalf("error=%v",e)}
}


// Test-only guard; no secrets are used. Production credentials must require TLS.
type singleAttemptCredentials struct { calls atomic.Int32 }
func (*singleAttemptCredentials) RequireTransportSecurity() bool { return false }
func (g *singleAttemptCredentials) GetRequestMetadata(ctx context.Context,_ ...string)(map[string]string,error){
 if e:=ctx.Err();e!=nil{return nil,e}
 if g.calls.Add(1)!=1{return nil,errors.New("transport replay blocked")}
 return nil,nil
}
func TestGRPCRefusedStreamSingleAttempt(t *testing.T) {
 // HTTP/2 server explicitly refuses the first RPC before application processing.
 // Subsequent streams are refused as well; stats count all attempted RPCs.
 ln,err:=net.Listen("tcp","127.0.0.1:0"); if err!=nil { t.Fatal(err) }; defer ln.Close()
 var streams atomic.Int32
 done:=make(chan struct{})
 go func(){ defer close(done); c,e:=ln.Accept(); if e!=nil{return}; defer c.Close(); c.SetDeadline(time.Now().Add(4*time.Second))
  pre:=make([]byte,len(http2.ClientPreface)); if _,e=io.ReadFull(c,pre);e!=nil{return}
  f:=http2.NewFramer(c,c); if f.WriteSettings()!=nil{return}
  for { frame,e:=f.ReadFrame();if e!=nil{return};switch x:=frame.(type){
  case *http2.SettingsFrame: if !x.IsAck(){if f.WriteSettingsAck()!=nil{return}}
  case *http2.HeadersFrame: streams.Add(1);if f.WriteRSTStream(x.StreamID,http2.ErrCodeRefusedStream)!=nil{return}
  case *http2.PingFrame: if !x.IsAck(){if f.WritePing(true,x.Data)!=nil{return}}
  } }
 }()
 s:=new(attemptStats)
 cc,e:=grpc.NewClient("passthrough:///"+ln.Addr().String(),grpc.WithTransportCredentials(insecure.NewCredentials()),grpc.WithDisableRetry(),grpc.WithStatsHandler(s)); if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 guard:=new(singleAttemptCredentials)
 _,e=hp.NewHealthClient(cc).Check(ctx,&hp.HealthCheckRequest{},grpc.PerRPCCredentials(guard))
 cc.Close();ln.Close();<-done
 if e==nil{t.Fatal("expected refused stream failure")}
 t.Logf("logical calls=1 stats begins=%d transparent=%d wire streams=%d error=%v",s.begins.Load(),s.transparent.Load(),streams.Load(),e)
 if streams.Load()==0 {t.Fatal("fault injection did not reach server")}
 if streams.Load()!=1 || guard.calls.Load()!=2 {t.Fatalf("guard failed: wire=%d credential calls=%d",streams.Load(),guard.calls.Load())}
 t.Logf("credential guard rejected second attempt: %v",e)
}

