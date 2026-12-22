package devmode

import (
	"fmt"
	"time"

	"SeeAll/internal/model"
)

func ShowFuncMetrics(
	category string,
	posts []model.Post,
	total time.Duration,
) {

	if !isDev() {
		return
	}
	if isPrewarming.Load() {
		return
	}

	usage := model.TakeFuncUsage()

	fmt.Println("NEWS REQUEST")
	fmt.Println("Type:", category)
	fmt.Println("Posts:", len(posts))

	fmt.Printf(
		"Total: %dms\n",
		total.Milliseconds(),
	)

	fmt.Println("RSS:", usage.RSS)
	fmt.Println("JSONRSS:", usage.JSONRSS)
	fmt.Println("ATOM:", usage.Atom)
	fmt.Println("-------------------")

	for name, metric := range getSourceMetrics() {

		logSourceMetric(
			"request source",
			name,
			metric,
		)
	}

	resetSourceMetrics()
}
