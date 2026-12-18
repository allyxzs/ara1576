
package main
import ("fmt";"math";"sort")
type Item struct{Name string `json:"name"`;Category string `json:"category"`;Status string `json:"status"`;Severity int `json:"severity"`;Note string `json:"note,omitempty"`}
type Input struct{Place string `json:"place"`;Items []Item `json:"items"`}
type Metric struct{Label string `json:"label"`;Value float64 `json:"value"`}
type Result struct{Agent string `json:"agent"`;Place string `json:"place"`;Score float64 `json:"score"`;Earned float64 `json:"earned"`;Possible float64 `json:"possible"`;Counts map[string]int `json:"counts"`;Critical int `json:"criticalFailures"`;Priorities []Item `json:"priorities"`;Recommendations []string `json:"recommendations"`;Metrics []Metric `json:"metrics"`;Lines []string `json:"lines"`;Disclaimer string `json:"disclaimer"`}
func round1(x float64)float64{return math.Round(x*10)/10}
func Analyze(in Input)(Result,error){
 if len(in.Items)==0{return Result{},fmt.Errorf("items must not be empty")}
 counts:=map[string]int{"pass":0,"partial":0,"fail":0,"na":0};var earned,possible float64;critical:=0;var pri []Item
 for _,it:=range in.Items{
  if it.Severity<1||it.Severity>5{return Result{},fmt.Errorf("severity for %q must be 1-5",it.Name)}
  if _,ok:=counts[it.Status];!ok{return Result{},fmt.Errorf("status for %q must be pass, partial, fail or na",it.Name)}
  counts[it.Status]++
  if it.Status=="na"{continue}
  possible+=float64(it.Severity)
  switch it.Status{case "pass":earned+=float64(it.Severity);case "partial":earned+=float64(it.Severity)/2;pri=append(pri,it);case "fail":pri=append(pri,it);if it.Severity>=4{critical++}}
 }
 if possible==0{return Result{},fmt.Errorf("at least one applicable item is required")}
 sort.Slice(pri,func(i,j int)bool{if pri[i].Severity!=pri[j].Severity{return pri[i].Severity>pri[j].Severity};return pri[i].Name<pri[j].Name})
 if pri==nil{pri=[]Item{}}
 score:=round1(earned/possible*100)
 recs:=[]string{}
 for _,p:=range pri{recs=append(recs,fmt.Sprintf("Fix %q (%s, %s, severity %d) and re-audit with disabled users before calling it done.",p.Name,p.Category,p.Status,p.Severity))}
 if len(recs)==0{recs=append(recs,"No barriers flagged; re-audit after any layout or website change.")}
 place:=in.Place;if place==""{place="Unnamed place"}
 lines:=[]string{fmt.Sprintf("%s: score %.1f%% (%.1f/%.0f weighted points)",place,score,earned,possible),
  fmt.Sprintf("pass %d · partial %d · fail %d · n/a %d · critical failures %d",counts["pass"],counts["partial"],counts["fail"],counts["na"],critical)}
 if len(pri)>0{lines=append(lines,fmt.Sprintf("Priority: %s (%s, severity %d)",pri[0].Name,pri[0].Status,pri[0].Severity))}
 return Result{Agent:"ara1576",Place:place,Score:score,Earned:earned,Possible:possible,Counts:counts,Critical:critical,Priorities:pri,Recommendations:recs,
  Metrics:[]Metric{{"score %",score},{"pass",float64(counts["pass"])},{"partial",float64(counts["partial"])},{"fail",float64(counts["fail"])}},
  Lines:lines,Disclaimer:DisclaimerEN},nil
}
func DemoInput()Input{return Input{Place:"Community Library (fictional)",Items:[]Item{
 {"Step-free entrance","entrance","pass",5,""},{"Ramp slope and handrails","entrance","partial",5,""},
 {"Accessible toilet","facilities","fail",4,""},{"Tactile signage","signage","fail",3,""},
 {"Website colour contrast","website","partial",4,""},{"Keyboard navigation","website","pass",4,""},
 {"Hearing loop","facilities","na",3,""},{"Staff accessibility training","people","pass",2,""}}}}
