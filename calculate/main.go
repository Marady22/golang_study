package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

type Calculate struct {
	num1 float32
	num2 float32
}

func (c *Calculate) add() float32 {
	result := c.num1 + c.num2
	fmt.Printf("%.2f + %.2f = %.2f\n", c.num1, c.num2, result)
	return result
}

func (c *Calculate) Substruct() int16 {
	result := c.num1 - c.num2
	fmt.Printf("%.2f - %.2f = %.2f\n", c.num1, c.num2, result)
	return int16(result)
}
func (c *Calculate) multiple() int16 {
	result := c.num1 * c.num2
	fmt.Printf("%.2f x %.2f = %.2f", c.num1, c.num2, result)
	return int16(result)
}
func (c *Calculate) Divice() float32 {
	if c.num2 == 0 {
		fmt.Println("can't device with number 0")
		return 0
	}
	result := c.num1 / c.num2
	fmt.Printf("%.2f / %.2f = %.2f", c.num1, c.num2, result)
	return result
}
func (c *Calculate) Ppower() float32 {
	result := c.num1
	for i := float32(1); i < c.num2; i++ {
		result *= c.num1
	}
	fmt.Printf("%.2f ^ %.2f = %.2f", c.num1, c.num2, result)
	return result
}
func (c *Calculate) Percent() float32 {
	result := (c.num1 / c.num2) * 100
	fmt.Printf("%.2f is %.2f%% of %.2f", c.num1, result, c.num2)
	return result
}
func (c *Calculate) Modulus() int16 {
	result := int16(c.num1) % int16(c.num2)
	fmt.Printf("%d %% %d = %d\n", int16(c.num1), int16(c.num2), result)
	return result
}

func (c *Calculate) clear() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls") // Windows
	} else {
		cmd = exec.Command("clear") // Linux or macOS
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func (c *Calculate) Exit() {
	fmt.Println("Exit the program")
}

func main() {
	var num1, num2 float32
	var choice int

	fmt.Println("---simple Calculate---")
	fmt.Printf("Enter First number: ")
	fmt.Scan(&num1)
	fmt.Printf("Enter Second Number: ")
	fmt.Scan(&num2)

	calc := Calculate{
		num1: num1,
		num2: num2,
	}

	fmt.Println("---Choose Operation---")
	fmt.Printf("1. Add (+)\n")
	fmt.Printf("2. Subtract (-)\n")
	fmt.Println("3. Multiply (x)")
	fmt.Println("4. Divide (/)")
	fmt.Println("5. Power (^)")
	fmt.Println("6. Percent (%)")
	fmt.Println("7. Modulus (%)") //សំណល់
	fmt.Println("8. Clear")
	fmt.Println("9. Exit")

	fmt.Printf("Enter your choice (1-9): \n")
	fmt.Printf("Enter your choice (1-8): \n")
	fmt.Scan(&choice)
	if choice <= 0 || choice > 9 {
		fmt.Println("Invalid choice. Exiting.")

	}

	switch choice {
	case 1:
		calc.add()
	case 2:
		calc.Substruct()
	case 3:
		calc.multiple()
	case 4:
		calc.Divice()
	case 5:
		calc.Ppower()
	case 6:
		calc.Percent()
	case 7:
		calc.Modulus()
	case 8:
		calc.clear()
	case 9:
		calc.Exit()
		return
	}
	fmt.Println()
}
