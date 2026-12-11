
import pandas as pd
import streamlit as st
import plotly.express as px

# --------------------------------------------------
# Page Configuration
# --------------------------------------------------

st.set_page_config(
    page_title="Football Player Analytics Dashboard",
    page_icon="🏈",
    layout="wide"
)

# --------------------------------------------------
# Load Dataset
# --------------------------------------------------

@st.cache_data
def load_data():
    return pd.read_csv("player_stats.csv")


df = load_data()

# --------------------------------------------------
# Dashboard Title
# --------------------------------------------------

st.title("🏈 Football Player Analytics Dashboard")

st.write(
    "Explore quarterback performance, passing statistics, "
    "touchdowns, and interceptions."
)

st.divider()

# --------------------------------------------------
# Sidebar Filters
# --------------------------------------------------

st.sidebar.header("Dashboard Filters")

teams = sorted(df["Team"].unique())

selected_teams = st.sidebar.multiselect(
    "Select Teams",
    options=teams,
    default=teams
)

filtered_df = df[df["Team"].isin(selected_teams)]

if filtered_df.empty:
    st.warning("Please select at least one team.")
    st.stop()

# --------------------------------------------------
# Key Performance Indicators (KPIs)
# --------------------------------------------------

st.subheader("Key Performance Indicators")

total_players = len(filtered_df)
total_passing_yards = filtered_df["Passing Yards"].sum()
total_touchdowns = filtered_df["Touchdowns"].sum()
average_completion = filtered_df["Completion Percentage"].mean()

col1, col2, col3, col4 = st.columns(4)

col1.metric(
    "Total Players",
    f"{total_players}"
)

col2.metric(
    "Total Passing Yards",
    f"{total_passing_yards:,}"
)

col3.metric(
    "Total Touchdowns",
    f"{total_touchdowns:,}"
)

col4.metric(
    "Average Completion",
    f"{average_completion:.1f}%"
)

st.divider()

# --------------------------------------------------
# Passing Yards Bar Chart
# --------------------------------------------------

st.subheader("Passing Yards by Player")

passing_chart = px.bar(
    filtered_df.sort_values(
        "Passing Yards",
        ascending=False
    ),
    x="Player",
    y="Passing Yards",
    color="Team",
    title="Total Passing Yards",
    labels={
        "Player": "Quarterback",
        "Passing Yards": "Passing Yards"
    },
    hover_data=["Touchdowns", "Interceptions"]
)

passing_chart.update_layout(
    xaxis_tickangle=-45
)

st.plotly_chart(
    passing_chart,
    use_container_width=True
)

# --------------------------------------------------
# Touchdowns vs. Interceptions Scatter Chart
# --------------------------------------------------

st.subheader("Touchdowns vs. Interceptions")

scatter_chart = px.scatter(
    filtered_df,
    x="Interceptions",
    y="Touchdowns",
    color="Team",
    size="Passing Yards",
    hover_name="Player",
    title="Quarterback Touchdown and Interception Comparison",
    labels={
        "Interceptions": "Interceptions",
        "Touchdowns": "Touchdowns",
        "Passing Yards": "Passing Yards"
    }
)

st.plotly_chart(
    scatter_chart,
    use_container_width=True
)

st.divider()

# --------------------------------------------------
# Player Statistics Table
# --------------------------------------------------

st.subheader("Player Statistics Data")

st.dataframe(
    filtered_df,
    use_container_width=True,
    hide_index=True
)

# --------------------------------------------------
# Dashboard Insights
# --------------------------------------------------

st.subheader("Performance Insights")

top_passer = filtered_df.loc[
    filtered_df["Passing Yards"].idxmax()
]

top_touchdown_player = filtered_df.loc[
    filtered_df["Touchdowns"].idxmax()
]

col1, col2 = st.columns(2)

with col1:
    st.info(
        f"**Passing Yards Leader:** "
        f"{top_passer['Player']} with "
        f"{top_passer['Passing Yards']:,} passing yards."
    )

with col2:
    st.info(
        f"**Touchdown Leader:** "
        f"{top_touchdown_player['Player']} with "
        f"{top_touchdown_player['Touchdowns']} touchdowns."
    )

# --------------------------------------------------
# Footer
# --------------------------------------------------

st.divider()

st.caption(
    "CMPS360 - Module 8 Assignment 2 | "
    "Data Analytics and Dashboard Development"
)
