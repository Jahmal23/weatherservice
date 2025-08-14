# Weather API

HTTP server that serves current weather forecasts using the National Weather Service API.

# Approach:
The specs say that this assessment should take one hour, so I didn't want to over-engineer this solution.
It's an iterative work in progress that provides the foundation for further improvements.
This approach mimics real life as we often need to deliver MVP's to satisfy the immediate business needs.

Improvements have been marked throughout the code as //todo -

## API

### Get Forecast
```
GET /forecast/{lat}/{lon}
```

**Parameters:**
- `lat`: Latitude coordinate
- `lon`: Longitude coordinate

**Response:**
```json
{
  "shortForecast": "Partly Cloudy",
  "characterization": "hot"
}
```

**Temperature Characterization:**
- `hot`: > 80°F
- `cool`: < 40°F
- `moderate`: everything else :) 

## Usage

```bash
# Start server
go run main.go

# Get forecast for Dallas, TX
curl localhost:8080/forecast/32.780544/-96.806458
```

## Dependencies

- `github.com/gin-gonic/gin`

## Testing

```bash
go test ./...
```