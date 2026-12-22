package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/lib/pq"
	"github.com/vlakevas/rss-gator/internal/config"
	"github.com/vlakevas/rss-gator/internal/database"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cmds := commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("feeds", handlerFeeds)

	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gator <command> [args...]")
		fmt.Fprintf(os.Stderr, "commands: %s\n", strings.Join(cmds.names(), ", "))
		os.Exit(1)
	}

	cfg, err := config.Read()
	if err != nil {
		exitWithError(err)
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		exitWithError(fmt.Errorf("couldn't open database: %w", err))
	}
	// sql.Open doesn't connect; ping so a bad db_url fails here with a clear message.
	if err := db.Ping(); err != nil {
		exitWithError(fmt.Errorf("couldn't connect to database (check db_url in ~/.gatorconfig.json): %w", err))
	}

	mainState := &state{
		cfg: &cfg,
		db:  database.New(db),
	}

	cmd := command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}

	if err := cmds.run(mainState, cmd); err != nil {
		exitWithError(err)
	}
}

// exitWithError prints err to stderr as "error: ..." and exits with status 1.
func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}
