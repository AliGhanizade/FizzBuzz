package fizzbuzz

import "fmt"

func getFinalNumber() (max int, err error) {
	fmt.Print("Type the maximum number for FizzBuzz: ")
	_, err = fmt.Scanf("%d", &max)

	if err != nil {
		fmt.Println("Invalid input. Please enter a valid number.")
		return 0, err
	}
	return

}

func fizzBuzz(max int) {
	for i := 1; i <= max; i++ {
		switch {
		case i%15 == 0:
			fmt.Printf("FizzBuzz : %d \n",i)
		case i%3 == 0:
			fmt.Printf("Fizz : %d \n",i)
		case i%5 == 0:
			fmt.Printf("Buzz : %d \n",i)
		default:
			fmt.Println(i)
		}

	}

}

func RunGame() {
	max, err := getFinalNumber()
	if err != nil {
		return
	}
	fizzBuzz(max)
}
