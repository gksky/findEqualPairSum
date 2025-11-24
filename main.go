package main
import (
    "fmt"
    "errors"
)

const e = "no solution"

func FindEqualPairSum(nums []int) ([]int, error) {
    if len(nums) < 4 {
        return []int{}, errors.New(e)
    }

    sums := make(map[int][]int, 6)
    
    for i := 0; i < len(nums)-1; i++ {
        for j := i+1; j < len(nums); j++ {
            sum := nums[i]+nums[j]
            sumIndexes, exist := sums[sum]
            if exist && sumIndexes[0] != i && sumIndexes[1] != j {
                return []int{sumIndexes[0], sumIndexes[1], i, j}, nil
            } else {
                sums[sum] = []int{i, j}
            }
        }
    }
    
    return []int{}, errors.New(e)
}

func main() {
    result, err := FindEqualPairSum([]int{1, 3, 6, 700, 800, 900})
    if err != nil {
        fmt.Println(err)
    } else {
        fmt.Println(result)
    }
}
