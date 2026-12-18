package cmd

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/heguangyu1989/celo/internal/gitlab"
	"github.com/heguangyu1989/celo/pkg/p"
	"github.com/spf13/cobra"
)

func GetMRCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mr",
		Short: "GitLab merge request review utilities",
	}

	cmd.AddCommand(getMRCommentsCmd())
	cmd.AddCommand(getMRReplyCmd())
	cmd.AddCommand(getMRResolveCmd(true))
	cmd.AddCommand(getMRResolveCmd(false))
	cmd.AddCommand(getMRCommentCmd())
	return cmd
}

func getMRCommentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comments <mr-iid>",
		Short: "list merge request discussions/comments",
		Args:  cobra.ExactArgs(1),
		RunE:  runMRCommentsCmd,
	}
	cmd.Flags().String("author", "", "filter by author username")
	cmd.Flags().Bool("open-only", false, "only show unresolved discussions")
	cmd.Flags().String("output", "json", "output format: json, yaml, table")
	return cmd
}

func runMRCommentsCmd(cmd *cobra.Command, args []string) error {
	if len(args) < 1 {
		return errors.New("comments requires mr-iid")
	}
	mrIID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid mr iid %q: %w", args[0], err)
	}
	author, _ := cmd.Flags().GetString("author")
	openOnly, _ := cmd.Flags().GetBool("open-only")
	output, _ := cmd.Flags().GetString("output")

	client, err := gitlab.NewClientFromConfig()
	if err != nil {
		return err
	}
	projectID, err := gitlab.ProjectIDFromGit()
	if err != nil {
		return err
	}

	discussions, err := client.ListMRDiscussions(projectID, mrIID, 100)
	if err != nil {
		return err
	}
	filtered := gitlab.FilterDiscussions(discussions, gitlab.ReviewFilter{
		Author:   author,
		OpenOnly: openOnly,
	})

	switch output {
	case "json":
		return p.PrintJSON(filtered)
	case "yaml":
		return p.PrintYAML(filtered)
	case "table":
		printDiscussionsTable(filtered)
		return nil
	default:
		return fmt.Errorf("unsupported output format: %s", output)
	}
}

func printDiscussionsTable(discussions []gitlab.Discussion) {
	for _, d := range discussions {
		n := d.FirstNote()
		if n == nil {
			continue
		}
		resolved := "open"
		if !n.Resolvable {
			resolved = "note"
		} else if n.Resolved {
			resolved = "resolved"
		}
		loc := ""
		if n.Position != nil {
			line := ""
			if n.Position.NewLine != nil {
				line = fmt.Sprintf(":%d", *n.Position.NewLine)
			} else if n.Position.OldLine != nil {
				line = fmt.Sprintf(":%d", *n.Position.OldLine)
			}
			loc = n.Position.NewPath + line
		}
		body := strings.ReplaceAll(n.Body, "\n", " ")
		if len(body) > 120 {
			body = body[:120] + "..."
		}
		fmt.Printf("%s\t%s\t%s\t%s\t%s\n", d.ID, resolved, n.Author.Username, loc, body)
	}
}

func getMRReplyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reply <mr-iid> <discussion-id> <body>",
		Short: "reply to a discussion thread",
		Args:  cobra.ExactArgs(3),
		RunE:  runMRReplyCmd,
	}
}

func runMRReplyCmd(cmd *cobra.Command, args []string) error {
	if len(args) < 3 {
		return errors.New("reply requires mr-iid, discussion-id and body")
	}
	mrIID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid mr iid %q: %w", args[0], err)
	}
	discussionID := args[1]
	body := args[2]

	client, err := gitlab.NewClientFromConfig()
	if err != nil {
		return err
	}
	projectID, err := gitlab.ProjectIDFromGit()
	if err != nil {
		return err
	}
	return client.ReplyToDiscussion(projectID, mrIID, discussionID, body)
}

func getMRResolveCmd(resolved bool) *cobra.Command {
	use := "resolve"
	short := "resolve a discussion thread"
	if !resolved {
		use = "unresolve"
		short = "unresolve a discussion thread"
	}
	return &cobra.Command{
		Use:   use + " <mr-iid> <discussion-id>",
		Short: short,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			mrIID, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid mr iid %q: %w", args[0], err)
			}
			discussionID := args[1]

			client, err := gitlab.NewClientFromConfig()
			if err != nil {
				return err
			}
			projectID, err := gitlab.ProjectIDFromGit()
			if err != nil {
				return err
			}
			return client.ResolveDiscussion(projectID, mrIID, discussionID, resolved)
		},
	}
}

func getMRCommentCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "comment <mr-iid> <body>",
		Short: "create a top-level comment on a merge request",
		Args:  cobra.ExactArgs(2),
		RunE:  runMRCommentCmd,
	}
}

func runMRCommentCmd(cmd *cobra.Command, args []string) error {
	if len(args) < 2 {
		return errors.New("comment requires mr-iid and body")
	}
	mrIID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid mr iid %q: %w", args[0], err)
	}
	body := args[1]

	client, err := gitlab.NewClientFromConfig()
	if err != nil {
		return err
	}
	projectID, err := gitlab.ProjectIDFromGit()
	if err != nil {
		return err
	}
	return client.CreateMRNote(projectID, mrIID, body)
}
