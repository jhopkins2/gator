# gator

Gator is a CLI application that suscribes, fetchs, and aggregates posts from RSS feeds. It is written using Go with its database being Postgresql. 

## Requirements

Go version: 1.25.2
Postgresql version: 16.16
Goose version: 3.30.2

### External Go Modules
github.com/google/uuid v1.6.0
github.com/lib/pq v1.12.3 (Postgresql support)

## Installation

### 1. Clone the repo
`git clone https://github.com/jhopkins2/gator.git`

### 2. Install Postgresql

1. Installation

Debian-based OS

`sudo apt update
sudo apt install postgresql postgresql-contrib`

macOS

`brew install postgresql@16`

2. Verifying Installation

`psql --version`

3. Starting Postgresql Server

Debian-based OS

`sudo service postgresql start`

macOS

`brew services start postgresql@16`

4. Create gator database

Connect to server

`psql postgres //macOS
sudo -u postgres psql //Debian`

You see a new terminal prompt:
`postgres=#`

Create a new database
`CREATE DATABASE gator;`

Connect to database
`\c gator`

The terminal should change
`gator=#`

To exit
`\q`

### 3. Configuration File

1. In your home directory create a file called, .gatorconfig.json

2. Write to your config file this:
`{
  "db_url": "connection_string_goes_here",
  "current_user_name": "username_goes_here"
}`

DB Connection String Form protocol://username:password@host:port/database

- macOS Example
`postgres://wagslane:@localhost:5432/gator`

- Debian-based Example
`postgres://postgres:postgres@localhost:5432/gator`

For debian-based systems you may have to establish a password for the postgres user.
Connect to the database and use this:
`ALTER USER postgres WITH PASSWORD 'postgres';`

3. Save the file

### 4. Goose

1. Install Goose

`go install github.com/pressly/goose/v3/cmd/goose@latest`

2. Navigate to the subdirectory of sql/schema

3. Migrate the database to version 5

Up migration command

`goose postgres '<connection_string>' up`

You may have to run this command multiple times to get it to version 5

The database should look like this at version 5
          
| Schema |       Name       | Type  |  Owner  |
|--------|------------------|-------|---------|
| public | feed_follows     | table | postgres |
| public | feeds            | table | postgres |
| public | goose_db_version | table | postgres |
| public | posts            | table | postgres |
| public | users            | table | postgres |

### 5. gator installation

Once you have the database and configuration file set, install gator
Navigate to the root directory of gator and execute this command

`go install .`

To execute gator commands, you only need to use:
`gator <gator_command> <arg>`

Once you've installed gator, you'll want to register a user
`gator register <user_name>`

### 6. gator commands
| Command | Arg | Description |
|---------|-----|-------------|
| register | username | creates a new user |
|login| username | logins in an existing user |
| users | none | lists the registered users |
| reset | none | removes all users |
| addfeed | feed-name and feed-url | creates a db entry for the feed |
| agg | duration (use standard duration string syntax like '1s', '1m', '1h') | collects posts from registered feeds. meant to run in a different terminal |
| feeds | none | lists registered feeds for users to suscribe to |
| follow | feed-url | allows the user to suscribe to a registered feed |
| following | none | lists the feeds the user is suscribed to |
| unfollow | feed-url | unsuscribes the user to that registered feed |
| browse | post-limit | lists a number of posts from suscribed feeds up to the post-limit |

### 7. gator usage
1. Register a user
`gator register <user_name>`

2. Add feeds
`gator addfeed <feed_name> <feed_url>`

3. Start another terminal window and aggregate posts from register feeds
`gator agg <time_between_scrapes>`

4. Browse posts
`gator browse <post_limit>`

## Planned Extensions

1. Add concurrency and a service manager to the agg command.
2. Add sorting and filtering options to the browse command.
3. Add pagination to the browse command.
4. Bookmarking posts.
5. Add a TUI to allow user to read posts in the terminal.
