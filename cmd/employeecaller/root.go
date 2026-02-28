package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/koki-develop/go-fzf"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

// Employee struct to hold the employee data from the API response
type employee struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Address  struct {
		Street  string `json:"street"`
		Suite   string `json:"suite"`
		City    string `json:"city"`
		Zipcode string `json:"zipcode"`
		Geo     struct {
			Lat string `json:"lat"`
			Lng string `json:"lng"`
		} `json:"geo"`
	} `json:"address"`
	Phone   string `json:"phone"`
	Website string `json:"website"`
	Company struct {
		Name        string `json:"name"`
		CatchPhrase string `json:"catchPhrase"`
		Bs          string `json:"bs"`
	} `json:"company"`
}

// Root command for the CLI application
var (
	rootCmd = &cobra.Command{
		Use:   "employeecaller",
		Short: "Employee API Caller",
		Long:  `Employee API Calls`,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			pterm.DefaultBasicText.Println("Welcome to the Employee API Caller")
			cmd.Help()
		},
	}

	runCmd = &cobra.Command{
		Use:   "get",
		Short: "Get the Employee API",
		Long:  "Get the Employee API",
		Run: func(cmd *cobra.Command, args []string) {
			pterm.DefaultBasicText.Println("Running the Employee API Caller")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			employees := GetEmployeeAPI(ctx)
			PrintEmployees(employees)
		},
	}

	filteredCmd = &cobra.Command{
		Use:   "search",
		Short: "Filter the Employess via any parameter",
		Long:  "Filter the Employees via any parameter",
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			pterm.DefaultBasicText.Println("Searching the Employee API with filters")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			employees := GetEmployeeAPI(ctx)

			city, _ := cmd.Flags().GetString("city")
			username, _ := cmd.Flags().GetString("username")
			email, _ := cmd.Flags().GetString("email")
			website, _ := cmd.Flags().GetString("website")
			interactive, _ := cmd.Flags().GetBool("interactive")

			if interactive {
				employees = applyFzfFilter(employees, "")
				if len(employees) == 0 {
					pterm.DefaultBasicText.Println("No employees matched the interactive filter.")
					return
				}
				pterm.DefaultBasicText.Println("Employees after interactive filtering:")
				PrintEmployees(employees)
				return
			}

			filteredEmployees := applyFilters(employees, city, username, email, website)
			PrintEmployees(filteredEmployees)
		},
	}
)

func init() {
	rootCmd.Root()
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(filteredCmd)
	filteredCmd.Flags().String("city", "", "City to filter the employees by")
	filteredCmd.Flags().String("username", "", "Username to filter the employees by")
	filteredCmd.Flags().String("email", "", "Email to filter the employees by")
	filteredCmd.Flags().String("website", "", "Website to filter the employees by")
	filteredCmd.Flags().Bool("interactive", true, "Enable interactive filtering with fzf")
}

// The main function to execute the root command
func main() {
	if err := rootCmd.Execute(); err != nil {
		pterm.Error.Println(err)
		os.Exit(1)
	}
}

// Function to fetch the employee data from the API and return it as a slice of employee structs
func GetEmployeeAPI(ctx context.Context) []employee {

	// making the API call to fetch the employee data
	url := "https://jsonplaceholder.typicode.com/users"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		pterm.Error.Println("Error creating request:", err)
		return nil
	}
	req.Header.Add("Accept", "*/*")

	// adding the spinner
	spinner, _ := pterm.DefaultSpinner.Start("Fetching Employee API...")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		spinner.Stop()
		pterm.Error.Println("Error fetching employee data:", err)
		return nil
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	spinner.Stop()
	if err != nil {
		pterm.Error.Println("Error reading response body:", err)
		return nil
	}

	// unmarshalling the response into the employee struct
	var employees []employee
	err = json.Unmarshal(body, &employees)
	if err != nil {
		pterm.Error.Println("Error unmarshalling the response:", err)
		return nil
	}

	return employees
}

// Printing the employees in proper table format
func PrintEmployees(employees []employee) {
	tableData := pterm.TableData{{"ID", "Name", "Username", "Email", "Phone", "Website"}}
	for _, emp := range employees {
		tableData = append(tableData, []string{
			fmt.Sprintf("%d", emp.ID),
			emp.Name,
			emp.Username,
			emp.Email,
			emp.Phone,
			emp.Website,
		})
	}
	pterm.DefaultTable.WithHasHeader().WithData(tableData).Render()
}

// Applying the filters to the employee data based on the provided parameters
func applyFilters(employees []employee, city, username, email, website string) []employee {
	var filtered []employee
	for _, emp := range employees {
		if city != "" && emp.Address.City != city {
			continue
		}
		if username != "" && emp.Username != username {
			continue
		}
		if email != "" && emp.Email != email {
			continue
		}
		if website != "" && emp.Website != website {
			continue
		}
		filtered = append(filtered, emp)
	}
	return filtered
}

type stringItems []string

func (s stringItems) ItemString(i int) string {
	return s[i]
}

func (s stringItems) Len() int {
	return len(s)
}

func applyFzfFilter(employees []employee, query string) []employee {
	if len(employees) == 0 {
		return nil
	}

	var items []string
	for _, emp := range employees {
		items = append(items, fmt.Sprintf("%d: %s (%s)", emp.ID, emp.Name, emp.Username))
	}

	if query != "" {
		pterm.DefaultBasicText.Printf("Filtering with query: %s\n", query)
		matches := fzf.Search(stringItems(items), query)

		var filtered []employee
		for _, match := range matches {
			filtered = append(filtered, employees[match.Index])
		}
		return filtered
	}

	fz, err := fzf.New()
	if err != nil {
		pterm.Error.Println("Error creating fzf instance:", err)
		return nil
	}

	idx, err := fz.Find(items, func(i int) string {
		return items[i]
	})
	if err != nil {
		pterm.Error.Println("Error finding matches:", err)
		return nil
	}

	var filtered []employee
	for _, i := range idx {
		filtered = append(filtered, employees[i])
	}

	return filtered
}
