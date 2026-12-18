
package main
import ("os";"regexp";"strings";"testing")
func TestDemoScore(t *testing.T){r,e:=Analyze(DemoInput());if e!=nil{t.Fatal(e)};if r.Score!=57.4||r.Earned!=15.5||r.Possible!=27{t.Fatalf("%+v",r)}}
func TestDemoCountsCritical(t *testing.T){r,_:=Analyze(DemoInput());if r.Counts["pass"]!=3||r.Counts["fail"]!=2||r.Critical!=1{t.Fatalf("%+v",r.Counts)}}
func TestPriorityOrder(t *testing.T){r,_:=Analyze(DemoInput());if r.Priorities[0].Name!="Ramp slope and handrails"||r.Priorities[1].Name!="Accessible toilet"{t.Fatalf("%+v",r.Priorities)}}
func TestAllPass(t *testing.T){r,e:=Analyze(Input{Place:"X",Items:[]Item{{"Door","entrance","pass",5,""}}});if e!=nil||r.Score!=100{t.Fatalf("%v %+v",e,r)}}
func TestInvalidStatus(t *testing.T){if _,e:=Analyze(Input{Items:[]Item{{"Door","e","maybe",3,""}}});e==nil{t.Fatal("expected error")}}
func TestInvalidSeverity(t *testing.T){if _,e:=Analyze(Input{Items:[]Item{{"Door","e","pass",9,""}}});e==nil{t.Fatal("expected error")}}
func TestEmpty(t *testing.T){if _,e:=Analyze(Input{});e==nil{t.Fatal("expected error")}}
func TestChart(t *testing.T){r,_:=Analyze(DemoInput());s:=ChartSVG(r);if !strings.Contains(s,"57.4")||!strings.Contains(s,"#22d3ee"){t.Fatal(s)}}
func TestI18nKeysEqual(t *testing.T){p:=Page();keys:=func(seg string)map[string]bool{m:=map[string]bool{};for _,x:=range regexp.MustCompile(`"(\w+)":`).FindAllStringSubmatch(seg,-1){if x[1]!="en"&&x[1]!="pt"&&x[1]!="es"{m[x[1]]=true}};return m}
 en:=keys(p[strings.Index(p,`"en": {`):strings.Index(p,`"pt": {`)]);pt:=keys(p[strings.Index(p,`"pt": {`):strings.Index(p,`"es": {`)]);es:=keys(p[strings.Index(p,`"es": {`):strings.Index(p,`};const DEMO`)])
 if len(en)!=len(pt)||len(en)!=len(es){t.Fatalf("%d %d %d",len(en),len(pt),len(es))}
 for k:=range en{if !pt[k]||!es[k]{t.Fatalf("missing %s",k)}}
 for _,s:=range []string{"data-lang","localStorage","ara1576-lang","not legal advice"}{if !strings.Contains(p,s){t.Fatalf("page missing %s",s)}}}
func TestReadmes(t *testing.T){for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{b,e:=os.ReadFile(f);if e!=nil{t.Fatal(e)};s:=string(b);for _,x:=range []string{"README.pt-BR.md","README.es.md","demo.gif"}{if !strings.Contains(s,x){t.Fatalf("%s missing %s",f,x)}}}}
