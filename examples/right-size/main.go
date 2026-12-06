// Command right-size prints what each running instance costs, whether its
// plan fits, and what a better-fitting plan would change on the bill. It only
// reads.
//
//	PANTECH_API_KEY=PAN_… go run ./examples/right-size
package main

import (
	"context"
	"fmt"
	"log"

	pantech "github.com/Pantech-Dynamics/pantech-go"
)

func main() {
	c, err := pantech.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	for vm, err := range c.Instances.All(ctx, &pantech.ListParams{Limit: 100}) {
		if err != nil {
			log.Fatal(err)
		}
		if vm.ObservedState != "running" {
			continue
		}
		s, err := c.Instances.GetSizing(ctx, vm.ID)
		if err != nil {
			log.Printf("%s: %v", vm.Name, err)
			continue
		}
		price := "(no price)"
		if s.MonthlyPrice != nil {
			price = money(*s.MonthlyPrice)
		}
		marker := ""
		if s.PartnerRecommendation {
			marker = " (partner recommendation)"
		}
		fmt.Printf("%-24s %s a month on %s: %s%s\n", vm.Name, price, s.Plan.Name, s.Reason, marker)
		if s.Verdict == pantech.InstanceSizeIdle {
			fmt.Printf("%-24s idle for a week: nothing is stopped for you\n", "")
		}
		if g := s.Suggestion; g != nil {
			how := "resize it"
			if g.How == pantech.InstanceSizeByNewInstance {
				how = "create a new instance and move to it"
			}
			fmt.Printf("%-24s %s would cost %s a month: %s\n", "", g.Plan.Name, money(g.MonthlyPrice), how)
		}
	}
}

// money formats minor units: 1700000 NGN is "NGN 17000.00".
func money(m pantech.InstanceInsightMoney) string {
	return fmt.Sprintf("%s %d.%02d", m.Currency, m.AmountMinor/100, m.AmountMinor%100)
}
