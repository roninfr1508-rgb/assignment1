package company

import "fmt"

type Employee interface {
	GetDetails() string
}

// C2 Employees
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-Time] ID: %d, Name: %s, Monthly Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	total := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("[Part-Time] ID: %d, Name: %s, Rate: %.2f, Hours: %.1f, Total: %.2f", p.ID, p.Name, p.HourlyRate, p.HoursWorked, total)
}

// C3 Company
type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

// C4  Add Employees
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

// C5
func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No employees in the company.")
		return
	}
	for _, emp := range c.Employees {
		fmt.Println(emp.GetDetails())
	}
}

func RunDemo() {
	comp := NewCompany()

	fmt.Println("\nCompany")
	if err := comp.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 350000}); err != nil {
		fmt.Println("Error:", err)
	}
	if err := comp.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 2500, HoursWorked: 80}); err != nil {
		fmt.Println("Error:", err)
	}
	if err := comp.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Duplicate", MonthlySalary: 100000}); err != nil {
		fmt.Println("Error:", err)
	}

	comp.ListEmployees()
}
