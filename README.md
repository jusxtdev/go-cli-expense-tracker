# CLI Expense Tracker

## User Functinalities
- Add Expense: Users can add a new expense by providing details such as title, amount, date, and description.
- View Expenses: Users can view a list of all their expenses.
- Delete Expense: Users can delete an expense by specifying its ID.

## App functionalities
- Data Storage: A JSON file to store expense data persistently.
- Error Handling: The app handles errors gracefully, providing informative messages to the user when something goes wrong.
- Flags: Command-line flags to specify the action (add, view, delete) and the necessary parameters for each action.

## Expense Data Structure
Each expense is represented as a JSON object with the following structure:
```json
{
  "id": "unique-identifier",
  "title": "Expense Title",
  "amount": 100.00,
  "date": "2024-06-01",
  "description": "Optional description of the expense"
}
```