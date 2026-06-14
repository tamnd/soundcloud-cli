package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	var kind string
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search SoundCloud for tracks, users, or playlists",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			limit := a.effectiveLimit(20)
			switch kind {
			case "tracks", "track", "":
				tracks, err := a.client.SearchTracks(cmd.Context(), query, limit)
				if err != nil {
					return mapFetchErr(err)
				}
				return a.renderOrEmpty(tracks, len(tracks))
			case "users", "user", "artists", "artist":
				users, err := a.client.SearchUsers(cmd.Context(), query, limit)
				if err != nil {
					return mapFetchErr(err)
				}
				return a.renderOrEmpty(users, len(users))
			case "playlists", "playlist", "sets", "set":
				playlists, err := a.client.SearchPlaylists(cmd.Context(), query, limit)
				if err != nil {
					return mapFetchErr(err)
				}
				return a.renderOrEmpty(playlists, len(playlists))
			default:
				return codeError(exitUsage, fmt.Errorf("unknown kind %q: use tracks|users|playlists", kind))
			}
		},
	}
	cmd.Flags().StringVarP(&kind, "kind", "k", "tracks", "what to search: tracks|users|playlists")
	return cmd
}

func (a *App) userCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "user <permalink>",
		Short: "Fetch a SoundCloud user profile by permalink (e.g. skrillex)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			user, err := a.client.UserProfile(cmd.Context(), args[0])
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty([]any{user}, 1)
		},
	}
}
