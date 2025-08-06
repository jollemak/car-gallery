# Cars Viewer

Cars Viewer is a web application that displays car data fetched from a JSON API. Users can search for cars by name and filter results by category, manufacturer, and year.

## How to Use

1. Open the Cars Viewer web application.
2. Use the search bar to find cars by name.
3. Apply filters using the Category, Manufacturer, and Year dropdown menus.
4. Click on a car to view more details.
5. Compare different cars by selecting their checkboxes and pressing the Compare button.
6. The application tracks user interactions using cookies:
   - When a user searches for or clicks on a specific manufacturer or category 5 times, a recommendation message will be displayed based on their preferences.

## Running the Application

To start both the API server and the Go server, follow these steps:

1. Navigate to the `cars` folder:
   ```sh
   cd cars
   ```
2. Run the `make` command to start the servers:
   ```sh
   make
   ```

- The Go server runs on `http://localhost:8080`.
- The API server runs on `http://localhost:3000`.

## Stopping the Servers

To stop both servers, run:
```sh
make kill
```

