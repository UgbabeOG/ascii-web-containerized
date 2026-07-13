# ASCII Web - ASCII Art Generator

A simple yet powerful web application built with Go that converts text into beautiful ASCII art. Choose from multiple banner styles and instantly visualize your text in stunning ASCII format.

## Features

✨ **Multiple Banner Styles**
- Standard: Classic ASCII banner style
- Shadow: Enhanced shadow effect ASCII art
- Thinkertoy: Decorative ASCII art style

🎨 **Interactive Web Interface**
- Real-time ASCII art generation
- Form-based user input with banner selection
- Clean and responsive web design

💾 **Download Functionality**
- Generate ASCII art and download as `.txt` file
- Preserve formatting for easy sharing and printing

🧪 **Comprehensive Testing**
- Unit tests for all HTTP handlers
- Tests for ASCII art generation logic
- Text parsing and normalization tests
- Performance benchmarks included

📦 **Docker Support**
- Multi-stage Docker build for optimized image size
- Alpine Linux base for minimal footprint
- Easy containerization and deployment

## Prerequisites

- Go 1.26.3 or higher
- Docker (optional, for containerized deployment)
- Git

## Installation

### Local Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/UgbabeOG/ascii-web-containerized.git
   cd ascii-web
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Run the application**
   ```bash
   go run main.go
   ```

   The application will start and listen on `http://localhost:8080`

### Docker Setup

1. **Build the Docker image**
   ```bash
   docker build -t ascii-web:latest .
   ```

2. **Run the container**
   ```bash
   docker run -p 8080:8080 ascii-web:latest
   ```

   The application will be available at `http://localhost:8080`

## Usage

### Web Interface

1. Open your browser and navigate to `http://localhost:8080`
2. Enter the text you want to convert to ASCII art in the input field
3. Select your preferred banner style from the dropdown:
   - **Standard**: Classic ASCII banner
   - **Shadow**: ASCII with shadow effect
   - **Thinkertoy**: Decorative ASCII style
4. Click **Generate** to see the ASCII art
5. Click **Download** to save the ASCII art as a text file

### Example

Input: `Hello`
Banner: `Standard`

Output:
```
 _    _     _ _ _
| |  | |   | | | |
| |__| | __| | | |
|  __  |/ _` | | |
| |  | | (_| | |_|
|_|  |_|\__,_|_(_)
```

## Development

### Project Structure

```
ascii-web/
├── main.go                    # Entry point and route setup
├── go.mod                     # Go module definition
├── Dockerfile                 # Multi-stage Docker build configuration
├── .dockerignore             # Files to exclude from Docker builds
├── .gitignore                # Git ignore rules
├── README.md                 # Project documentation
│
├── utils/
│   ├── handlers.go           # HTTP request handlers
│   ├── handlers_test.go      # Handler unit tests
│   ├── renderer.go           # ASCII art generation logic
│   └── renderer_test.go      # Renderer unit tests
│
├── templates/
│   └── index.html            # HTML template for the web interface
│
├── static/
│   └── style.css             # CSS styling
│
└── banners/
    ├── standard.txt          # Standard banner font
    ├── shadow.txt            # Shadow banner font
    └── thinkertoy.txt        # Thinkertoy banner font
```

### Running Tests

Run all tests with verbose output:
```bash
go test ./utils -v
```

Run tests with coverage:
```bash
go test ./utils -cover
```

Run benchmarks:
```bash
go test ./utils -bench=. -benchmem
```

## API Endpoints

### GET /
Returns the home page with the ASCII art generator form.

**Response:**
- Status: `200 OK`
- Content: HTML page

### POST /ascii-art
Generates ASCII art from the provided text and banner style.

**Parameters:**
- `text` (string, required): The text to convert to ASCII art
- `banner` (string, optional): Banner style (`standard`, `shadow`, `thinkertoy`). Defaults to `standard`

**Response:**
- Status: `200 OK` on success
- Content: HTML page with generated ASCII art or error message

**Example:**
```bash
curl -X POST http://localhost:8080/ascii-art \
  -d "text=Hello&banner=standard"
```

### POST /download
Generates ASCII art and returns it as a downloadable text file.

**Parameters:**
- `text` (string, required): The text to convert to ASCII art
- `banner` (string, optional): Banner style. Defaults to `standard`

**Response:**
- Status: `200 OK` on success
- Content-Type: `text/plain`
- Content-Disposition: `attachment; filename="ascii-art.txt"`

**Example:**
```bash
curl -X POST http://localhost:8080/download \
  -d "text=Hello&banner=standard" \
  -o ascii-art.txt
```

## Configuration

The application uses the following environment:

- **Port**: Fixed to `8080` (can be modified in `main.go`)
- **Templates**: Loaded from `./templates/index.html`
- **Banners**: Loaded from `./banners/` directory
- **Static Files**: Served from `./static/` directory

## Build Information

**Language:** Go 1.26.3  
**Docker Base Images:**
- Builder: `golang:1.26-alpine`
- Runtime: `alpine:3.19`

## Error Handling

The application handles the following error conditions gracefully:

- **Invalid banner style**: Returns an error message with the invalid style
- **Invalid ASCII characters**: Characters outside ASCII range 32-126 are rejected
- **Template rendering errors**: 500 Internal Server Error with error details
- **HTTP method validation**: 405 Method Not Allowed for incorrect HTTP methods
- **Path validation**: 404 Not Found for invalid URL paths

## Testing

The test suite includes:

- **Handler Tests**: Validates HTTP method checking and form parsing
- **Renderer Tests**: Tests ASCII art generation with different banner styles
- **Text Normalization Tests**: Ensures correct handling of different line endings (Unix, Windows, Mac)
- **Benchmark Tests**: Measures performance of text cleaning operations

### Test Results

```
TestHandleASCII_FormParsing       - Form parsing and HTTP method validation
TestHandleDownload_MethodValidation - Download endpoint method validation
TestGenerateASCII_InvalidBanner    - Invalid banner error handling
TestCleanText                      - Line ending normalization (6 scenarios)
```

## Contributing

Contributions are welcome! To contribute:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

Please ensure:
- All tests pass (`go test ./...`)
- Code is properly commented
- New features include appropriate tests

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For issues, questions, or suggestions, please open an [issue](https://github.com/UgbabeOG/ascii-web-containerized/issues) on GitHub.

## Acknowledgments

- Banner fonts sourced from ASCII art standards
- Built with Go's standard library `net/http` package
- Alpine Linux for efficient containerization
