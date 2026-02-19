package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"e-gov-agg/pkg/fetcher"
	"e-gov-agg/pkg/models"
	"e-gov-agg/pkg/printer"
)

func main() {
	var (
		lawType  int
		helpFlag bool
	)

	flag.IntVar(&lawType, "type", int(models.LawTypeAll), "法令種別 (1:全法令, 2:憲法・法律, 3:政令・勅令, 4:府省令・規則)")
	flag.BoolVar(&helpFlag, "h", false, "ヘルプを表示")
	flag.BoolVar(&helpFlag, "help", false, "ヘルプを表示")
	flag.Parse()

	if helpFlag {
		printHelp()
		os.Exit(0)
	}

	// 法令種別の検証
	lt := models.LawType(lawType)
	if lt < models.LawTypeAll || lt > models.LawTypeMinistryOrder {
		log.Fatalf("無効な法令種別です: %d (1-4の範囲で指定してください)\n", lawType)
	}

	log.Printf("法令一覧を取得中... (種別: %s)\n", lt.String())

	// フェッチャーの作成
	f := fetcher.NewFetcher()

	var lawNumbers []string
	var err error

	// 法令番号の取得
	if lt == models.LawTypeAll {
		log.Println("全種別を並列で取得します...")
		lawNumbers, err = f.FetchAllLawNumbers()
	} else {
		log.Printf("%sを取得します...\n", lt.String())
		lawNumbers, err = f.FetchLawNumbersByType(lt)
	}

	if err != nil {
		log.Fatalf("法令の取得に失敗しました: %v\n", err)
	}

	log.Printf("%d件の法令を取得しました\n", len(lawNumbers))

	// プリンターの作成と出力
	p := printer.NewPrinter()
	if err := p.PrintLawNumbers(lawNumbers); err != nil {
		log.Fatalf("出力に失敗しました: %v\n", err)
	}
}

func printHelp() {
	fmt.Println("e-gov法令番号取得ツール")
	fmt.Println("")
	fmt.Println("使い方:")
	fmt.Println("  e-gov-agg [オプション]")
	fmt.Println("")
	fmt.Println("オプション:")
	fmt.Println("  -type int")
	fmt.Println("        法令種別 (1:全法令, 2:憲法・法律, 3:政令・勅令, 4:府省令・規則) (デフォルト: 1)")
	fmt.Println("  -h, -help")
	fmt.Println("        ヘルプを表示")
	fmt.Println("")
	fmt.Println("例:")
	fmt.Println("  e-gov-agg                    # 全法令番号を取得")
	fmt.Println("  e-gov-agg -type 2            # 憲法・法律のみを取得")
	fmt.Println("  e-gov-agg -type 3            # 政令・勅令のみを取得")
}
