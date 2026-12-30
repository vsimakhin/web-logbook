[![GitHub Release](https://img.shields.io/github/v/release/vsimakhin/web-logbook)](https://github.com/vsimakhin/web-logbook/releases)

# Web-logbook

Web-logbook is a simple, free and open-source pilot logbook application written in Go and React.

It follows the EASA/UK CAA logbook layout out of the box, and with custom fields and configurable time and date formats (including FAA decimal time) it can also be set up for FAA-style logbook.

It lets you record and manage flight records, track licenses and certifications, visualize flights on a map, attach documents, and export a fully formatted PDF logbook (A4 and A5) you can print, sign, and use as a regular paper logbook.

The application is a single binary and stores data locally using SQLite by default.

![EASA/UK CAA Logbook](./readme-assets/logbook.png)

Why this project? Web-logbook was created to provide a simple, self-hosted logbook while keeping full control of your data. It runs locally and does not require a subscription or external services. Built by pilots for pilots.

---

## Quick Start

- Download the latest [release](https://github.com/vsimakhin/web-logbook/releases) and run the binary
- Then open your browser and type `http://localhost:4000`
- Voilà! You have your logbook ready to use!

The application will automatically create a local SQLite database on the first start.

---

# Table of Contents

- [Features](#features)
- [Changelog](#changelog)
- [Usage](#usage)
  - [Docker & Kubernetes](#docker--kubernetes)
  - [CLI options](#cli-options)
- [Supported Operating Systems and Requirements](#supported-operating-systems-and-requirements)
- [Interface](#interface)
- [Airports Databases](#airports-databases)
- [Advanced Configuration](#advanced-configuration)
- [API](#api)
- [Contributing / New features / Issues](#contributing--new-features--issues)
- [Contributors](#contributors)
- [Tech stack](#tech-stack)
- [License](#license)

---

# Features

- EASA/UK CAA style flight logbook, adaptable FAA format
- Export logbook to PDF (A4 and A5 formats), with custom fields and column layout
- Flight map with route visualization
- Automatic night-time calculation
- Aircraft, airports, and persons management
- License and certification tracking
- CSV import and export
- Attachments for flight records
- Custom user-defined fields
- Customizable layout for flight record fields and logbook table columns
- Edit multiple flight records directly in the logbook table
- Configurable time (H:MM, HH:MM, FAA decimal) and date formats
- Shareable user profiles (layouts, custom fields, PDF settings)
- Custom CSS and JS support
- Dashboard statistics and currency tracking

---

# Changelog

## [5.2.0] - 30.12.2026

- Fix: PDF export remarks font size now scales smoothly in 0.1 pt steps to fit the cell width instead of dropping in large fixed steps.
- Fix: Removed obsolete database fields for custom fields that could cause errors when creating new custom fields.
- Fix: Extended PDF export now applies the configured date format to simulator session dates.
- Update: Golang and npm packages/security patches.

## [5.1.0] - 23.12.2026

- Update: Golang and npm packages/security patches.
- New: Named API keys can now be created and revoked in Settings (with optional read-only scope).
- New: Currency rules can now be filtered by aircraft type in addition to aircraft categories.
- Fix: Table sorting state is now preserved in local storage across navigation.
- Fix: Sorting the logbook by date now uses departure time as a tie-breaker for flights on the same day.

## [5.0.2] - 01.12.2026

- Fix: Night time calculation for return flights.

## [5.0.1] - 30.11.2026

- Fix: Person matching during CSV import no longer falls back to last-name-only lookup when a first or middle name is present.

## [5.0.0] - 29.11.2026

:fire: Special thanks to everyone who contributed ideas, suggested new features, reported bugs, and participated in testing the alpha/beta releases. I really appreciate your time and effort in helping make v5 a better release!

:warning: This is a major release with a database migration (time and date fields are converted to a new internal format). Back up your database before upgrading.

#### Flight records and logbook

- New: Edit multiple flight records directly in the logbook table.
- New: Configurable time formats: H:MM, HH:MM, and FAA decimal.
- New: Configurable date formats: DD/MM/YYYY, YYYY-MM-DD, and MM/DD/YYYY.
- New: Flight record fields can be resized, reordered, or hidden via the new Layout button. Fields and Layout items now live in a separate menu on the Flight Record page.
- New: Logbook table columns can be reordered by drag-and-drop and added or removed in Fields & Layout.
- New: Custom field type 'autocomplete', which suggests unique values from previous flights.
- Update: Aircraft and aircraft category tables now show total times.
- Fix: Inaccurate night time calculation on flights crossing or close to twilight (error of up to several minutes on long flights).

#### PDF export

- New: A4 and A5 PDF export supports custom fields, category grouping, and totals for custom duration and number fields.
- New: Customizable PDF column layout, with page-divider support for two-page A5 exports.
- New: 'PDF Header' and 'PDF Category' for custom fields to customize column headers in the PDF export.
- New: "New PDF Page" option on flight records to force a page break before a specific record.
- Fix: Signature image in PDF export footer now preserves aspect ratio instead of stretching to cell.

#### Maps and statistics

- Update: Sim sessions are included in the stats.
- Update: Added proper map layer attributions and copyright notices.
- Fix: Inaccurate stats calculation (flights, routes, airports) on the Map and Dashboard pages.

#### Other

- New: The -custom-dir option adds your own custom.css and/or custom.js to the UI (see example [here](https://github.com/benbox69/web-logbook-horizon))
- New: Download and upload of user profiles on the Settings page, to share flight record and logbook table layouts, custom fields, and PDF export settings.
- Update: The Settings page is reorganized into two sections: General and Fields & Layout.
- Update: Optimized HTTP requests to reduce redundant calls.
- Update: Time fields are stored as integer minutes and dates as ISO YYYY-MM-DD, separate from the displayed format.
- Update: Golang and npm packages and security patches.
- Fix: An interrupted database migration no longer leaves the logbook in a broken state.
- Fix: An aircraft type went missing in Aircrafts after the airplane type was changed.
- FIx: Licensing table row span for the columns.

## [4.10.0] - 24.09.2026

- Fix: The Tags filter on the Map page wasn't working properly.
- Update: Improved multiple-selection options and filtering logic in the Filter panel.
- New: Split Code/Name field for the Custom Airports into two separate fields.
- Update: Golang and npm packages/security patches.

The full changelog is [here](https://github.com/vsimakhin/web-logbook/blob/main/CHANGELOG.md)

---

# Usage

## Local installation

You can clone the repo and compile the binaries yourself, or just download the latest ones for your operating system from the [releases](https://github.com/vsimakhin/web-logbook/releases).

1. Download the latest release from https://github.com/vsimakhin/web-logbook/releases
2. Extract the archive to a directory of your choice
3. Start the application
   * Windows:
     * Double-click on the `web-logbook.exe`.
   * Linux/macOS:
     * Open a terminal and navigate to the directory
     * Run `./web-logbook` or double-click on the `web-logbook` file.
4. Open your browser, type http://localhost:4000 and the application is ready to use
5. To close the application, press `Ctrl+C` in the terminal window or just close it

**Note**: Windows and macOS may display a security warning because the binary is not digitally signed. You can safely allow it to run.

### Upgrading

To upgrade, stop the application, replace the binary with the new version, and start it again. The database is migrated automatically on the first start.

:warning: **Upgrading from v4 to v5 migrates your data** (time and date fields are converted to a new internal format). Before upgrading, back up your database: copy the `web-logbook.sql` file for SQLite, or make a dump for MySQL. If you used a custom `-dsn`, back up that file instead.

## Docker & Kubernetes

For a quick start using Docker:
```sh
docker run -p 4000:4000 vsimakhin/web-logbook:latest
```
Check the [readme](./docker/README.md) for more details and Kubernetes deployment.

## CLI options
```sh
$ ./web-logbook -h
  -cert string
      certificate path (default "certs/localhost.pem")
  -custom-dir string
      Directory with optional custom.css and custom.js files that are added to the UI (default empty - disabled)
  -disable-authentication
      Disable authentication (in case you forgot login credentials)
  -dsn string
      Data source name {sqlite: file path|mysql: user:password@protocol(address)/dbname?param=value} (default "web-logbook.sql")
  -enable-https
      Enable TLS/HTTPS
  -engine string
      Database engine {sqlite|mysql} (default "sqlite")
  -env string
      Environment {dev|prod} (default "prod")
  -key string
      private key path (default "certs/localhost-key.pem")
  -port int
      Server port (default 4000)
  -url string
      Server URL (default empty - the app will listen on all network interfaces)
  -version
      Prints current version
```

---

# Supported Operating Systems and Requirements

Since the application is written in Go, it can run on any operating system after compiling the source code.

Prebuilt [binaries](https://github.com/vsimakhin/web-logbook/releases/latest) are available for Linux, macOS and Windows for x86_64 and ARM architectures.

You can access the application using any modern browser with JavaScript enabled.

## iOS Application

There is a [native iOS app](https://github.com/benbox69/web-logbook-ios) for the web-logbook built by [benbox69](https://github.com/benbox69). Give it a try https://apps.apple.com/app/id6830904745

## Database

No external database or other dependencies are needed. SQLite is built into the application and is used by default, and the database file is created automatically on the first start.

MySQL is optional, for those who prefer to store the data on a separate server. See [MySQL database](#mysql-database) for the setup.

---

# Interface

## Logbook

- Flight records table with filter for all fields and global search through all data
- Customizable columns: add, remove, and reorder them by drag-and-drop, with the layout saved to your user profile
- Edit multiple flight records directly in the table, with save or cancel
- Configurable time (H:MM, HH:MM, FAA decimal) and date (DD/MM/YYYY, YYYY-MM-DD, MM/DD/YYYY) formats
- Quick export to CSV
- Export to PDF (A4, A5) formats
- Automatic totals and subtotals calculation

![EASA/UK CAA Logbook](./readme-assets/logbook.png)

- Dark mode and mobile friendly

![EASA/UK CAA Logbook dark mode](./readme-assets/dark-mode.png)
![EASA/UK CAA Logbook mobile](./readme-assets/mobile-friendly.png)

- Custom themes [support](#custom-css-and-js)
- Native iOS application https://apps.apple.com/app/id6830904745 built by [benbox69](https://github.com/benbox69)

## Flight Records

- Flight record details
- Resizable, reorderable, and hideable fields, with the layout saved to your user profile
- Attachments
- Automatic night-time calculation
- Custom/user defined fields, including an autocomplete type that suggests values from your previous flights
- "New PDF Page" option to force a page break before a specific record in the PDF export
- Flight map
- KML and GPX track attachments support for SkyDemon and FlightRadar24
- Persons tracking
- Instructor/Examiner signature

![Flight record](./readme-assets/flight-record.png)

## Licensing & Certification

- Licenses and certificates
- Document attachments and preview
- Expiration tracking

![Licensing & Certification](./readme-assets/licensing-record.png)

## Map

- Flight map
- Date filters
- Routes and airports filters
- Aircraft filters
- Basic statistics (flights, routes, airports)
- Map options:
  - Route lines and track lines: show or hide them, and change their color and line style
  - Airport codes: show or hide them
  - Airport icon: choose between a plane, a pin, and a heart pin
  - Map base: Standard, Satellite, or Terrain

![Map of the flights](./readme-assets/map-example.png)

## Aircrafts

- Aircraft list
- Types
- Custom categories
- Total flight times for each aircraft and aircraft category

![Aircraft](./readme-assets/aircrafts.png)

## Airports

- Airport database
- Custom airports, with separate Code and Name fields
- Filters

![Airports](./readme-assets/airports.png)

## Persons

- Persons list for the recorded flight records
- Flight list for each person
- Custom user defined roles (Captain, First officer, Crew etc)

## Stats

- Dashboard statistics
- Statistics by year, type, and category
- Custom field support

![Dashboard](./readme-assets/dashboard.png)
![Stats](./readme-assets/stats-by-category.png)

## Currency

- Tracking currency and flight experience
- Different time frames: days, calendar months, calendar years, since date and all time

![Currency](./readme-assets/currency.png)

## Export

- Export to EASA/UK CAA PDF format (A4 and A5), adaptable to FAA
- PDF export formats with custom title pages (for example, include your CV automatically)
- Adjustable settings for each export format
- Custom fields in the PDF, with category grouping, custom headers and totals for duration and number fields
- Customizable PDF column layout, with page-divider support for two-page A5 exports
- "New PDF Page" option to force a page break before a specific record
- Instructor/Examiner signatures also included in the PDF export, with the signature image keeping its aspect ratio

![Export](./readme-assets/export.png)

### A4
![Export to PDF](./readme-assets/export-a4.png)

### A5
![Export to PDF](./readme-assets/export-a5-a.png)
![Export to PDF](./readme-assets/export-a5-b.png)

So in real life the logbook could look like
![Pilot logbook](./readme-assets/logbook_irl.jpg)

## Import

- CSV support
- Predefined formats
  - WebLogbook
  - Leon application (via export to CrewLounge link)
- Custom formats

## Settings

- Owner name, license and address, signature for the PDF exports
- Signature pad to automatically include signatures to the PDF exports
- Enable/Disable authentication (in case you need to expose the app to the public internet)
- Time (H:MM, HH:MM, FAA decimal) and date (DD/MM/YYYY, YYYY-MM-DD, MM/DD/YYYY) formats
- Previous flight experience
- Download and upload user profiles to share layouts, custom fields, and PDF export settings
- Download and upload databases for backup and restore


![Settings](./readme-assets/settings.png)

## Fields & Layout

- Custom names for the standard flight record fields
- Custom fields for the Flight record, with optional PDF Header and PDF Category for the PDF export
- Layout of flight record fields and logbook table columns

![Fields and Layout](./readme-assets/fields-and-layout.png)

---

# Airports Databases

The app supports 3 sources:
- https://github.com/mwgg/Airports/raw/master/airports.json - main JSON database of 28k+ airports.
- (default) https://github.com/vsimakhin/Airports/raw/master/airports.json - my local fork of the main JSON database,  to ensure that the app remains functional even if there are any breaking changes in the upstream.
- https://davidmegginson.github.io/ourairports-data/airports.csv - an alternate set of airports from https://ourairports.com/, which contains over 78k records, including small airfields and heliports. 

If you enable the `No ICAO codes filter` option, the app will ignore ICAO airport codes that contain numbers and dashes, which are not commonly used ICAO codes. By default, this option is unchecked, which makes the database slightly smaller and cleaner.

---

# Advanced Configuration

## HTTPS enable

You can generate your own certificate and key and store it in the different directories in your operating system. For that use `-key` and `-cert` parameters to specify the exact location and run the app with `-enable-https` flag.

## Custom CSS and JS

To change the look of the app or add small tweaks you can load your own stylesheet and/or script without rebuilding the app or setting up a reverse proxy. Create a directory with a `custom.css` and/or a `custom.js` file and pass it with the `-custom-dir` option:

```sh
./web-logbook -custom-dir /path/to/custom
```

```
/path/to/custom
├── custom.css
└── custom.js
```

- Both files are optional, the app adds only the files that exist. Without `-custom-dir` nothing changes.
- The files are read on every page load, so after editing a file just refresh the page (Ctrl+F5 if the browser keeps the old one), no restart is needed.
- The files are served without authentication (`/custom.css`, `/custom.js`), as they also have to be loaded on the login page. Do not put anything private in them.
- `custom.js` runs with full access to the page, so use only your own scripts.
- The app is built with MUI, which generates its own class names and injects its styles at runtime, so you may need more specific selectors or `!important` to override them.

For Docker, put the files into the mounted `/data` volume, for example `/data/custom`, and add the option to the command, see the [Docker readme](./docker/README.md#custom-css-and-js).

Check these projects:
- https://github.com/benbox69/web-logbook-horizon

|  |  |
|---|---|
| ![light](https://github.com/benbox69/web-logbook-horizon/raw/main/screenshots/logbook-light.png) | ![dark](https://github.com/benbox69/web-logbook-horizon/raw/main/screenshots/logbook-dark.png) |
| ![light](https://github.com/benbox69/web-logbook-horizon/raw/main/screenshots/stats-light.png) | ![dark](https://github.com/benbox69/web-logbook-horizon/raw/main/screenshots/stats-dark.png) |

- https://github.com/mreif08/web-logbook-flight-deck

|  |  |
|---|---|
| ![light](https://raw.githubusercontent.com/mreif08/web-logbook-flight-deck/main/screenshots/logbook-light.png) | ![dark](https://github.com/mreif08/web-logbook-flight-deck/raw/main/screenshots/logbook-dark.png) |
| ![light](https://github.com/mreif08/web-logbook-flight-deck/raw/main/screenshots/dashboard-light.png) | ![dark](https://github.com/mreif08/web-logbook-flight-deck/raw/main/screenshots/dashboard-dark.png) |


## MySQL database

**Disclaimer**: the main development is based on SQLite engine, so MySQL can potentially have some bugs. If you find one, please report in the issues.

To store all data, you can use MySQL database. To get started, create a database and a user with access to it. On the first run, the application will create all necessary tables and views. If you want to migrate your data from SQLite to MySQL, you can use the export to CSV function first and then import from CSV.

The DSN format for MySQL connections 
```
user:password@protocol(address)/dbname?param=value
```

For example, 
```
./web-logbook -engine mysql -dsn "web-logbook-user:pwd@tcp(192.168.0.222)/web-logbook"
```

## API

The backend exposes a REST (sort of) API for access to all logbook functionality. You can find the full list of the endpoints here https://github.com/vsimakhin/web-logbook/blob/main/app/routes.go#L26

### Authentication

If authentication is enabled, API requests require an `Authorization: Bearer <token>` header. You can use either a long-lived **API key** or a 24-hour **login JWT**.

#### API keys (recommended for integrations)

You can create and revoke named API keys in **Settings → Authentication → API Keys** (with an optional **Read-only** scope that allows only `GET`/`HEAD`/`OPTIONS` requests). API keys do not expire until revoked, and cannot access `/api/settings/*`, `/api/db/*`, `/api/auth/api-keys*`, or `/api/logout`.

```bash
curl http://127.0.0.1:4000/api/logbook/data \
  -H "Authorization: Bearer wlb_your_api_key_here"
```

#### Login JWT (24h expiry)

```bash
# get token
TOKEN=$(curl -s -X POST http://127.0.0.1:4000/api/login -H "Content-Type: application/json" -d '{"login": "login", "password": "password"}' | jq -r '.token')

# run request
curl http://127.0.0.1:4000/api/export/A4 -H "Authorization: Bearer $TOKEN" --output logbook.pdf
```

PowerShell for Windows (generated by ChatGPT)
```powershell
$response = Invoke-RestMethod -Uri "http://127.0.0.1:4000/api/login" `
  -Method POST `
  -Headers @{ "Content-Type" = "application/json" } `
  -Body '{"login": "login", "password": "password"}'

$token = $response.token

Invoke-WebRequest -Uri "http://127.0.0.1:4000/api/export/A4" `
  -Headers @{ "Authorization" = "Bearer $token" } `
  -OutFile "logbook.pdf"
```

### API examples

Download PDF A4 logbook
```bash
curl http://127.0.0.1:4000/api/export/A4 --output logbook.pdf
```

Get distance between LKPR and EDDM airports in nautical miles
```bash
curl http://127.0.0.1:4000/api/distance/LKPR/EDDM
```

Get night time in minutes for the flight from LKPR departed at 1600 UTC to the EDDM with arrival at 2012 UTC on 27/09/2025
```bash
curl -s -X POST http://localhost:4000/api/logbook/night \
  -H "Content-Type: application/json" \
  -d '{
    "date": "27/09/2025",
    "departure": {
      "place": "LKPR",
      "time": "1600"
    },
    "arrival": {
      "place": "EDDM",
      "time": "2012"
    }
  }' | jq -r '.data'
```

---

# Contributing / New features / Issues

In case you'd like to add some other features to the logbook or you found a bug, please open an "issue" here https://github.com/vsimakhin/web-logbook/issues with a description. I cannot promise I'll implement it or fix it at a reasonable time but at least I can take a look.

---

# Contributors

Thanks for bug reports, testing, improvements, and features suggestions:

<p align="left">
  <a href="https://github.com/Jacopx" title="Jacopx"><img src="https://github.com/Jacopx.png" width="40" height="40" alt="Jacopx" /></a>
  <a href="https://github.com/dimoniet" title="dimoniet"><img src="https://github.com/dimoniet.png" width="40" height="40" alt="dimoniet" /></a>
  <a href="https://github.com/ghost" title="maesteve"><img src="https://github.com/ghost.png" width="40" height="40" alt="maesteve" /></a>
  <a href="https://github.com/ken340" title="ken340"><img src="https://github.com/ken340.png" width="40" height="40" alt="ken340" /></a>
  <a href="https://github.com/morremeyer" title="morremeyer"><img src="https://github.com/morremeyer.png" width="40" height="40" alt="morremeyer" /></a>
  <a href="https://github.com/bbqman7089" title="bbqman7089"><img src="https://github.com/bbqman7089.png" width="40" height="40" alt="bbqman7089" /></a>
  <a href="https://github.com/danielkappelle" title="danielkappelle"><img src="https://github.com/danielkappelle.png" width="40" height="40" alt="danielkappelle" /></a>
  <a href="https://github.com/jvandergeer" title="jvandergeer"><img src="https://github.com/jvandergeer.png" width="40" height="40" alt="jvandergeer" /></a>
  <a href="https://github.com/eagleone84" title="eagleone84"><img src="https://github.com/eagleone84.png" width="40" height="40" alt="eagleone84" /></a>
  <a href="https://github.com/daman2k" title="daman2k"><img src="https://github.com/daman2k.png" width="40" height="40" alt="daman2k" /></a>
  <a href="https://github.com/fldroiddev" title="fldroiddev"><img src="https://github.com/fldroiddev.png" width="40" height="40" alt="fldroiddev" /></a>
  <a href="https://github.com/benoitfl" title="benoitfl"><img src="https://github.com/benoitfl.png" width="40" height="40" alt="benoitfl" /></a>
  <a href="https://github.com/Gaudv" title="Gaudv"><img src="https://github.com/Gaudv.png" width="40" height="40" alt="Gaudv" /></a>
  <a href="https://github.com/tumblebone" title="tumblebone"><img src="https://github.com/tumblebone.png" width="40" height="40" alt="tumblebone" /></a>
  <a href="https://github.com/marostegui" title="marostegui"><img src="https://github.com/marostegui.png" width="40" height="40" alt="marostegui" /></a>
  <a href="https://github.com/xtncl" title="xtncl"><img src="https://github.com/xtncl.png" width="40" height="40" alt="xtncl" /></a>
  <a href="https://github.com/leapparence" title="leapparence"><img src="https://github.com/leapparence.png" width="40" height="40" alt="leapparence" /></a>
  <a href="https://github.com/fuelflo" title="fuelflo"><img src="https://github.com/fuelflo.png" width="40" height="40" alt="fuelflo" /></a>
  <a href="https://github.com/chrp90" title="chrp90"><img src="https://github.com/chrp90.png" width="40" height="40" alt="chrp90" /></a>
  <a href="https://github.com/machullamanuel-cmyk" title="machullamanuel-cmyk"><img src="https://github.com/machullamanuel-cmyk.png" width="40" height="40" alt="machullamanuel-cmyk" /></a>
  <a href="https://github.com/AngusBell97" title="AngusBell97"><img src="https://github.com/AngusBell97.png" width="40" height="40" alt="AngusBell97" /></a>
  <a href="https://github.com/pedroponte" title="pedroponte"><img src="https://github.com/pedroponte.png" width="40" height="40" alt="pedroponte" /></a>
  <a href="https://github.com/benbox69" title="benbox69"><img src="https://github.com/benbox69.png" width="40" height="40" alt="benbox69" /></a>
  <a href="https://github.com/WildBlueUK" title="WildBlueUK"><img src="https://github.com/WildBlueUK.png" width="40" height="40" alt="WildBlueUK" /></a>
  <a href="https://github.com/Muchacho08" title="Muchacho08"><img src="https://github.com/Muchacho08.png" width="40" height="40" alt="Muchacho08" /></a>
  <a href="https://github.com/mattswainston" title="mattswainston"><img src="https://github.com/mattswainston.png" width="40" height="40" alt="mattswainston" /></a>
  <a href="https://github.com/jnko266" title="jnko266"><img src="https://github.com/jnko266.png" width="40" height="40" alt="jnko266" /></a>
  <a href="https://github.com/Samueld59" title="Samueld59"><img src="https://github.com/Samueld59.png" width="40" height="40" alt="Samueld59" /></a>
  <a href="https://github.com/Cyclic407" title="Cyclic407"><img src="https://github.com/Cyclic407.png" width="40" height="40" alt="Cyclic407" /></a>
  <a href="https://github.com/Thomas-DPRX" title="Thomas-DPRX"><img src="https://github.com/Thomas-DPRX.png" width="40" height="40" alt="Thomas-DPRX" /></a>
  <a href="https://github.com/dmoeyers" title="dmoeyers"><img src="https://github.com/dmoeyers.png" width="40" height="40" alt="dmoeyers" /></a>
  <a href="https://github.com/BabyDino" title="BabyDino"><img src="https://github.com/BabyDino.png" width="40" height="40" alt="BabyDino" /></a>
  <a href="https://github.com/mreif08" title="mreif08"><img src="https://github.com/mreif08.png" width="40" height="40" alt="mreif08" /></a>
  <a href="https://github.com/Shmiddy" title="Shmiddy"><img src="https://github.com/Shmiddy.png" width="40" height="40" alt="Shmiddy" /></a>
  <a href="https://github.com/BabyDino" title="BabyDino"><img src="https://github.com/BabyDino.png" width="40" height="40" alt="BabyDino" /></a>
</p>

---

# Tech stack

Backend:
* go-pdf https://codeberg.org/go-pdf/fpdf
* chi web-server https://github.com/go-chi/chi
* go-solar https://github.com/mstephenholl/go-solar
* sqlite https://modernc.org/sqlite
* mysql https://github.com/go-sql-driver/mysql
* golang-jwt https://github.com/golang-jwt/jwt/
* testify https://github.com/stretchr/testify

Frontend:
* ViteJS https://vite.dev/
* React https://react.dev/
* Material UI https://mui.com/material-ui/
* Openlayers https://openlayers.org/
* dayjs https://github.com/iamkun/dayjs
* TanStack Query https://tanstack.com/query/
* export-to-csv https://github.com/alexcaza/export-to-csv
* Signature Pad https://github.com/szimek/signature_pad
* PapaParse https://github.com/mholt/PapaParse
* compare-versions https://github.com/omichelsen/compare-versions
* file-type https://github.com/sindresorhus/file-type
* mapbox/togeojson https://github.com/mapbox/togeojson
* dnd-kit https://github.com/clauderic/dnd-kit
* react-grid-layout https://github.com/react-grid-layout/react-grid-layout


Map Sources:
* OpenStreetMap https://www.openstreetmap.org/
* Esri/ArcGIS Online https://www.arcgis.com/

---

<a href="https://www.star-history.com/?repos=vsimakhin%2Fweb-logbook&type=date&legend=bottom-right">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=vsimakhin/web-logbook&type=date&theme=dark&legend=bottom-right" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=vsimakhin/web-logbook&type=date&legend=bottom-right" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=vsimakhin/web-logbook&type=date&legend=bottom-right" />
 </picture>
</a>

# License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
