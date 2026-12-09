package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ekalinin/awsping"
)

var (
	repeats     = flag.Int("repeats", 1, "Number of repeats")
	useHTTP     = flag.Bool("http", false, "Use http transport (default is tcp)")
	useHTTPS    = flag.Bool("https", false, "Use https transport (default is tcp)")
	showVer     = flag.Bool("v", false, "Show version")
	verbose     = flag.Int("verbose", 0, "Verbosity level (0: name-latency); 1: code-name-latency; 2: code-name-tries-avg")
	service     = flag.String("service", "dynamodb", "AWS Service: ec2, sdb, sns, sqs, ...")
	listRegions = flag.Bool("list-regions", false, "Show list of regions")
	regionsSel  = flag.String("regions", "", "Comma-separated region code prefixes to check, e.g. us-,eu-west-1 (default all)")
)

func main() {
	flag.Parse()

	if *showVer {
		fmt.Println(awsping.Version)
		os.Exit(0)
	}

	regions := awsping.GetRegions().Filter(*regionsSel)
	if len(regions) == 0 {
		_, _ = fmt.Fprintf(os.Stderr, "no regions match %q (see -list-regions)\n", *regionsSel)
		os.Exit(1)
	}

	if *listRegions {
		lo := awsping.NewOutput(awsping.ShowOnlyRegions, 0)
		if err := lo.Show(&regions); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	awsping.CalcLatency(regions, *repeats, *useHTTP, *useHTTPS, *service)
	lo := awsping.NewOutput(*verbose, *repeats)
	if err := lo.Show(&regions); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
