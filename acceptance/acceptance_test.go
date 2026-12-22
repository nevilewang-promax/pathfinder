package acceptance

import (
    "os"
    "os/exec"
    "path/filepath"
    "testing"
    "strings"
    "strconv"
	"fmt"
    "time"
)

func TestAcceptance(t *testing.T) {
    start := time.Now()
    cases := []struct{
        name string
        dir string
    } {
        {
            name : "It completes the movements in no more than 6 turns for 4 trains between bond_square and space_port", 
            dir : "case1",
        },
        {
            name : "It completes the movements in no more than 8 turns for 10 trains between jungle and desert:", 
            dir : "case2",
        },
        {
            name : "It completes the movements in no more than 11 turns for 20 trains between beginning and terminus:", 
            dir : "case3",
        },
        {
            name : "It completes the movements in no more than 6 turns for 4 trains between two and four:", 
            dir : "case4",
        },
        {
            name : "It completes the movements in no more than 6 turns for 9 trains between beethoven and part:", 
            dir : "case5",
        },
        {
            name : "It completes the movements in no more than 8 turns for 9 trains between small and large:", 
            dir : "case6",
        },                                        
    }

    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            input := filepath.Join("testdata", tc.dir, "input.txt")
            expected, err := os.ReadFile(filepath.Join("testdata", tc.dir, "expected.txt"))

            if err != nil {
                fmt.Println(err)
                return
            }

            //get expected values
            expectedValues := string(expected)
            expectedArr := strings.Split(expectedValues, "\n")
            startStation := strings.TrimSpace(strings.Split(expectedArr[0], ":")[1])
            endStation := strings.TrimSpace(strings.Split(expectedArr[1], ":")[1])
            trainNum := strings.TrimSpace(strings.Split(expectedArr[2], ":")[1])
            maxTurns := strings.TrimSpace(strings.Split(expectedArr[3], ":")[1])       

            max, err := strconv.Atoi(maxTurns) 

            if err != nil {
                return
            }

			cmd := exec.Command(
				"go",
				"run",
				"..",
				input,
				startStation,
				endStation,
				trainNum,
			)

            output, err := cmd.CombinedOutput()
            if err != nil {
                t.Fatalf("%v\n%s", err, output)
            }
            
            converted := string(output)
            //fmt.Println(converted)
            convertedArr := strings.Split(converted, "\n")
            turns := strings.TrimSpace(strings.Split(convertedArr[0], ":")[1])
            
            result, err := strconv.Atoi(turns)

            if err != nil {
                fmt.Println(err)
                return                
            }

            if result > max {
                t.Fatalf("output mismatch")
            }
        })
    }
    t.Logf("execution time: %v", time.Since(start))
}