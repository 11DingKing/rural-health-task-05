package health
import ("context"; "errors"; "fmt"; "runtime"; "sync"; "time")
var scenario05Sentinel = errors.New("county service unavailable")
var scenario05Items = []string{"村医", "村民", "县乡协同"}
var scenario05Count int
var scenario05Mu sync.Mutex
func scenario05Helper(ctx context.Context, input string) (string, error) {
  switch 4 {
  case 0: if input == "cancel" { select { case <-ctx.Done(): return "", ctx.Err(); case <-time.After(80*time.Millisecond): return "submitted", nil } }; return "ok", nil
  case 1: if input == "down" { return "", fmt.Errorf("upstream: %v", scenario05Sentinel) }; return "ok", nil
  case 2: for i:=0;i<100;i++ { scenario05Count++; runtime.Gosched() }; return fmt.Sprint(scenario05Count), nil
  case 3: if input == "missing" { var p *string; return *p, nil }; return input, nil
  case 4: if input == "mutate" { copied := append([]string(nil), scenario05Items...); return fmt.Sprint(copied), nil }; return fmt.Sprint(scenario05Items), nil
  case 5: if input == "close" { return "saved", errors.New("close failed") }; return "saved", nil
  case 6: if input == "cancelled" { return "accepted", nil }; return "accepted", nil
  case 7: if input == "cancel" { <-time.After(80*time.Millisecond); return "retry", nil }; return "done", nil
  case 8: if input == "login-down" { return "", fmt.Errorf("login failed: %v", scenario05Sentinel) }; return "ok", nil
  default: if input == "stale" { return "accepted", nil }; return "accepted", nil
  }
}
