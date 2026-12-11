# Student Budget Calculator

print("=" * 40)
print("       STUDENT BUDGET CALCULATOR")
print("=" * 40)

print("\nWelcome! Let's calculate your monthly budget.")

# Get student information
student_name = input("\nEnter your name: ")

try:
    monthly_income = float(input("Enter your monthly income ($): "))

    if monthly_income < 0:
        print("Income cannot be negative.")
        exit()

    # Collect individual expense categories
    expense_categories = []

    print("\nEnter your three main expense categories:")

    for i in range(3):
        category = input(f"\nExpense category {i + 1}: ")
        amount = float(input(f"Amount spent on {category} ($): "))

        if amount < 0:
            print("Expense amounts cannot be negative.")
            exit()

        expense_categories.append({
            "category": category,
            "amount": amount
        })

    # Calculate total monthly expenses
    monthly_expenses = sum(
        expense["amount"] for expense in expense_categories
    )

    # Calculate remaining balance
    remaining_balance = monthly_income - monthly_expenses

    # Calculate savings percentage
    savings_percentage = (
        (remaining_balance / monthly_income) * 100
        if monthly_income > 0 else 0
    )

    # Determine budget status
    if remaining_balance > 0:
        budget_status = "You are within your budget!"
    elif remaining_balance == 0:
        budget_status = "You have used your entire income."
    else:
        budget_status = "Warning: You are spending more than you earn."

    # Display expense breakdown
    print("\n" + "=" * 40)
    print("          EXPENSE BREAKDOWN")
    print("=" * 40)

    for expense in expense_categories:
        print(
            f"{expense['category']}: "
            f"${expense['amount']:,.2f}"
        )

    # Display monthly budget report
    print("\n" + "=" * 40)
    print("          MONTHLY BUDGET REPORT")
    print("=" * 40)

    print(f"Student Name: {student_name}")
    print(f"Monthly Income: ${monthly_income:,.2f}")
    print(f"Monthly Expenses: ${monthly_expenses:,.2f}")
    print(f"Remaining Balance: ${remaining_balance:,.2f}")
    print(f"Savings Percentage: {savings_percentage:.2f}%")
    print(f"Budget Status: {budget_status}")

    print("=" * 40)

except ValueError:
    print("\nInvalid input. Please enter a valid number for income and expenses.")