
player = input("Player name: ")

try:
    yards = int(input("Passing yards: "))
    games = int(input("Games played: "))

    if games <= 0 or yards < 0:
        print("Enter positive games and nonnegative yards.")
    else:
        average = yards / games

        print(f"\nPlayer: {player}")
        print(f"Yards per game: {average:.2f}")

        if average >= 250:
            print("High passing production")
        else:
            print("Below 250 yards per game")

except ValueError:
    print("Please enter whole numbers.")
