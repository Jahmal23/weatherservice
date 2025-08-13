# Weather API

HTTP server that serves current weather forecasts using the National Weather Service API.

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
  "shortDescription": "Partly Cloudy",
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