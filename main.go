package main
import ("encoding/json";"fmt";"net/http";"os")
func disclaimer(lang string)string{switch lang{case "pt":return DisclaimerPT;case "es":return DisclaimerES;default:return DisclaimerEN}}
func printResult(r Result,lang string){fmt.Println("ARA 1576 — Accessibility Audit Planner (demo, 2026-12-18)");for _,l:=range r.Lines{fmt.Println(l)};fmt.Println(disclaimer(lang))}
func main(){
 args:=os.Args[1:];lang:="en";rest:=[]string{}
 for i:=0;i<len(args);i++{if args[i]=="--lang"&&i+1<len(args){lang=args[i+1];i++}else{rest=append(rest,args[i])}}
 cmd:="demo";if len(rest)>0{cmd=rest[0]}
 switch cmd{
 case "--version","version":fmt.Println("ara1576 1.0.0")
 case "demo":r,err:=Analyze(DemoInput());if err!=nil{fatal(err)};printResult(r,lang)
 case "audit":
  if len(rest)<2{fatal(fmt.Errorf("usage: ara1576 audit exemplo/audit.json"))}
  b,err:=os.ReadFile(rest[1]);if err!=nil{fatal(err)}
  var in Input;if err:=json.Unmarshal(b,&in);err!=nil{fatal(err)}
  r,err:=Analyze(in);if err!=nil{fatal(err)}
  enc:=json.NewEncoder(os.Stdout);enc.SetIndent(""," ");enc.Encode(r)
 case "grafico":
  r,_:=Analyze(DemoInput());svg:=ChartSVG(r)
  if len(rest)>1{if err:=os.WriteFile(rest[1],[]byte(svg),0644);err!=nil{fatal(err)}}else{fmt.Print(svg)}
 case "serve":
  fmt.Println("http://127.0.0.1:15760")
  if err:=http.ListenAndServe("127.0.0.1:15760",Handler());err!=nil{fatal(err)}
 default:fatal(fmt.Errorf("unknown command %q (demo, audit, grafico, serve, --version)",cmd))
 }
}
func fatal(err error){fmt.Fprintln(os.Stderr,"error:",err);os.Exit(1)}
