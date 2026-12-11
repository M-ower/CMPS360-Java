
def calculate_average(values):
    return sum(values) / len(values) if values else 0


weekly_yards = [245, 310, 198, 280]

print("Weekly Passing Yards")

for week, yards in enumerate(weekly_yards, start=1):
    print(f"Week {week}: {yards} yards")

average = calculate_average(weekly_yards)

print(f"\nAverage: {average:.2f} yards")
