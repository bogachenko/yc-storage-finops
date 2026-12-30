package probes

import (
 "context"
 "crypto/tls"
 "crypto/x509"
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
 "google.golang.org/grpc"
 "google.golang.org/grpc/credentials"
 hp "google.golang.org/grpc/health/grpc_health_v1"
 "google.golang.org/grpc/stats"
)

type tlsGuard struct { calls atomic.Int32; blocked atomic.Bool }
func (*tlsGuard) RequireTransportSecurity() bool { return true }
func (g *tlsGuard) GetRequestMetadata(ctx context.Context,_ ...string)(map[string]string,error){
 if e:=ctx.Err();e!=nil{return nil,e}
 if g.calls.Add(1)!=1{g.blocked.Store(true);return nil,errors.New("transport replay blocked")}
 return map[string]string{"authorization":"Bearer test-only"},nil
}

func TestTLSFaultAndManagedRetry(t *testing.T){
 for _,mode:=range []string{"refused","goaway"} {for _,streaming:=range []bool{false,true}{name:=mode+"/unary";if streaming{name=mode+"/stream"};t.Run(name,func(t *testing.T){
 // Reuse the standard library's local test certificate; trust it explicitly.
 certServer:=httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter,*http.Request){}))
 cert:=certServer.TLS.Certificates[0];pool:=x509.NewCertPool();pool.AddCert(certServer.Certificate());certServer.Close()
 ln,e:=tls.Listen("tcp","127.0.0.1:0",&tls.Config{Certificates:[]tls.Certificate{cert},NextProtos:[]string{"h2"},MinVersion:tls.VersionTLS12});if e!=nil{t.Fatal(e)}
 var mu sync.Mutex; var times []time.Time; var wg sync.WaitGroup; done:=make(chan struct{})
 go func(){defer close(done);for{c,e:=ln.Accept();if e!=nil{return};wg.Add(1);go func(){defer wg.Done();defer c.Close();c.SetDeadline(time.Now().Add(8*time.Second))
 pre:=make([]byte,len(http2.ClientPreface));if _,e:=io.ReadFull(c,pre);e!=nil{return}
 f:=http2.NewFramer(c,c);if f.WriteSettings()!=nil{return}
 for{fr,e:=f.ReadFrame();if e!=nil{return};switch x:=fr.(type){
 case *http2.SettingsFrame:if !x.IsAck(){if f.WriteSettingsAck()!=nil{return}}
 case *http2.HeadersFrame:
 mu.Lock();times=append(times,time.Now());mu.Unlock()
 if mode=="goaway"{if f.WriteGoAway(0,http2.ErrCodeNo, nil)!=nil{return}}else{if f.WriteRSTStream(x.StreamID,http2.ErrCodeRefusedStream)!=nil{return}}
 case *http2.PingFrame:if !x.IsAck(){if f.WritePing(true,x.Data)!=nil{return}}
 }}
 }()}}()
 defer func(){ln.Close();<-done;wg.Wait()}()
 ctx,cancel:=context.WithTimeout(context.Background(),6*time.Second);defer cancel()
 s:=new(attemptStats)
 cc,e:=grpc.NewClient("passthrough:///"+ln.Addr().String(),grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{RootCAs:pool,MinVersion:tls.VersionTLS12})),grpc.WithDisableRetry(),grpc.WithStatsHandler(s));if e!=nil{t.Fatal(e)};defer cc.Close()
 client:=hp.NewHealthClient(cc);g:=newGate(50*time.Millisecond)
 for i:=0;i<2;i++{guard:=new(tlsGuard)
 e:=g.run(ctx,func()error{if streaming{st,e:=client.Watch(ctx,&hp.HealthCheckRequest{},grpc.PerRPCCredentials(guard));if e!=nil{return e};_,e=st.Recv();return e};_,e:=client.Check(ctx,&hp.HealthCheckRequest{},grpc.PerRPCCredentials(guard));return e})
 if e==nil{t.Fatal("expected injected fault")}
 t.Logf("managed attempt=%d credentials calls=%d blocked=%v err=%v",i+1,guard.calls.Load(),guard.blocked.Load(),e)
 if !guard.blocked.Load(){t.Fatal("transparent attempt not observed or not blocked")}
 mu.Lock();n:=len(times);mu.Unlock();if n!=i+1{t.Fatalf("wire requests=%d want=%d",n,i+1)}
 }
 mu.Lock();defer mu.Unlock();d:=times[1].Sub(times[0]);t.Logf("wire requests=%d interval=%s transparent=%d",len(times),d,s.transparent.Load());if d<g.interval{t.Fatal("interval violated")}
 })}}
}
