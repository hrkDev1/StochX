# StochX

A terminal based Monte Caro stock simulator built in go  with bubble Tea

fetch historical market data , run parallel stochastic simulations across 4 financial models and campare them side by side , backtest model , calibration right from terminal 

## Screenshots

### `main` Branch (Minimal UI)

![StochX main branch UI](assets/stochx-main.png)

### `ui` Branch (enhanced ui - ai assisted)

![StochX ui branch UI](assets/stochx-ui.png)


## About the Project 
**Project Idea:** previously i learned about monte carlo simulation , so i think to create one by myself , and the best way to learn about something to use it thats why i created a small dashboard. even though dont understand completely each formula but understand basics.

**Concept:** pulling historic data from yfinance api , estamaticing returns and volatiity , and simulate thousands of futures and tell how much profit percentage is posible for you or not , 



## Installation 

main branch 
```cmd
curl -L -o stochx https://github.com/hrkDev1/StochX/releases/download/main-latest/stochx-main-linux-amd64

chmod +x stochx
./stochx
```

ui branch 
```cmd
curl -L -o stochx-ui https://github.com/hrkDev1/StochX/releases/download/ui-latest/stochx-ui-linux-amd64

chmod +x stochx-ui
./stochx-ui


```



## Features

- **4 Models**
    - **GBM** (Geometric Brownian Motion) with antithetic variates
    - **Bootstrap**(block bootstrap with logreturns)
    -**Merton** (jump diffusion Model)
    - **Heston** (stochastic volatility model)
- **Parallel Monte Carlo Engine:** Worker-pool simulation for faster execution.
- **Statistical Quantities added:** Mean, Median, P5/P95, Profit Probability, VaR 95%, VaR 99%, CVaR 95%, Avg/P95 Max Drawdown, Skewness, Excess Kurtosis.
- **Live symbol search:** search any symbol from any stock exchange
- **Terminal Histogram:** Visual distribution of simulated final prices.
- **Model Comparison:** Side-by-side table comparing GBM, Bootstrap, Merton, and Heston
- **Convergence Check:** Track how the simulated mean, `±95% CI`, and profit probability stabilize across path counts.
- **Rolling Backtest:** Evaluates P5–P95 coverage and VaR95 exceedance rates across different historical windows.

extra Features in `ui` Branch
- better ui 
- saved Watchlist
- History Range Cycling
- backtesting with differnet days 
- extra metrics like - exp returns , ploss , annual Vol



## Tech Stack
- **Go** (`go 1.27.5`)
- **Bubble Tea** (`charmbracelet/bubbletea`)
- **Bubbles** (`charmbracelet/bubbles`)
- **Lip Gloss** (`charmbracelet/lipgloss`)
- **Sonic** (`bytedance/sonic`)


## Challenges
one of the trickiest bugs I ran into was inside the parallel Monte Carlo engine- because i was weak in coroutines - the bug was a veriable for the block bootstap instead of logreturns  i use nor returns , since each time normal was random . so the end calculation were wrong , 

# Development

just install go and you are good to go , 

### Run `main` (minimal UI)
```bash
git clone https://github.com/hrkDev1/StochX.git
cd StochX
go run .
```

### Run `ui` (enhanced tabbed UI)
```bash
git clone -b ui https://github.com/hrkDev1/StochX.git
cd StochX
go run .
```

## Build & Verify

```bash
go build ./...
go vet ./...
```


