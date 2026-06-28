# ElectroGear - E-Commerce Computer Accessories Shop

A high-performance e-commerce web application featuring premium computer accessories. Built with a Go web server backend, a JSON REST API, and an interactive, modern, client-side frontend using HTML5, Vanilla CSS, and JavaScript.

## Tech Stack & Architecture

- **Backend**: Go (Golang) standard library server (using `net/http`) providing static file hosting and API endpoints.
- **API Endpoints**:
  - `GET /api/products`: Retrieves all premium accessories (with descriptions, prices, specs, and categories).
  - `POST /api/orders`: Handles customer checkout, performs inventory checks, calculates totals, and logs order details.
- **Frontend**: Responsive single-page interface styled with modern Vanilla CSS (dark mode, glassmorphism, responsive grids, custom scrollbars, and keyframe animations).
- **Client Logic**: Local storage caching for cart persistence, real-time category filtering, search input matching, dynamic modals using native `<dialog>` elements, and custom toast notifications.
- **Visual Assets**: Custom product photography generated for each device type (mice, keyboards, monitors, audio, cameras, mousepads).

## Project Structure

```text
e-commerce-computer-accessories/
├── go.mod             # Go module file
├── main.go            # Go HTTP server and API logic
└── static/            # Static assets
    ├── index.html     # Main web page structure
    ├── style.css      # Premium styling (dark mode, glassmorphism)
    ├── app.js         # Client-side routing, cart, & form state
    └── images/        # Product image assets (generated)
        ├── gaming_mouse.png
        ├── mechanical_keyboard.png
        ├── curved_monitor.png
        ├── gaming_headset.png
        ├── webcam.png
        └── mousepad.png
```

## Running the Project

1. Open your terminal in the project directory:
   ```bash
   cd /Users/fazlerabbi/e-commerce-computer-accessories
   ```

2. Start the Go server:
   ```bash
   go run main.go
   ```

3. Open your browser and navigate to:
   [http://localhost:8080](http://localhost:8080)

## Features

- **Interactive Product Catalog**: Real-time filtering by categories (Mice, Keyboards, Monitors, etc.) and keyword search.
- **Detail Quick-View**: Modal displays listing product specifications dynamically.
- **Persistent Cart**: Local-storage cached shopping cart allowing volume updates and removals.
- **Robust Checkout Form**: Custom forms styled according to accessibility guidelines.
- **Interactive Feedback**: Instant toast notifications for additions, errors, and success updates.
# e-commarce-computer-accessories
