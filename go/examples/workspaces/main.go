// A container of its own for each user: one service, and a copy of it per user id. Safe to run
// again. Run it with ORKANT_TOKEN set to a token that may deploy: ORKANT_USER is the user it opens a copy
// for.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	orkant "github.com/SmartAlfred/orkant_iac/go"
)

func main() {
	if err := run(context.Background(), cmp.Or(os.Getenv("ORKANT_USER"), "anna")); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, user string) error {
	client, err := orkant.New()
	if err != nil {
		return err
	}
	workspaceID, err := workspace(ctx, client)
	if err != nil {
		return err
	}
	if _, err := client.PutCopy(ctx, workspaceID, user, orkant.PutCopyRequest{}); err != nil {
		return err
	}
	if _, err := client.StartCopy(ctx, workspaceID, user); err != nil {
		return err
	}
	// Only once you know who's asking: whoever has the link gets in.
	link, err := client.LinkCopy(ctx, workspaceID, user, orkant.LinkCopyRequest{Path: orkant.Set("/")})
	if err != nil {
		return err
	}
	fmt.Println(link.URL)
	return nil
}

// workspace is the id of the service with copies, made with its project if it isn't there.
func workspace(ctx context.Context, client *orkant.Client) (string, error) {
	token, err := client.GetToken(ctx)
	if err != nil {
		return "", err
	}
	if token.Organization == nil {
		return "", errors.New("this token has no organization")
	}
	projects, err := client.ListProjects(ctx, token.Organization.ID)
	if err != nil {
		return "", err
	}
	var projectID string
	for _, p := range projects.Data {
		if p.Name == "workspaces" {
			projectID = p.ID
		}
	}
	if projectID == "" {
		made, err := client.CreateProject(ctx, token.Organization.ID, orkant.CreateProjectRequest{Name: orkant.Set("workspaces")})
		if err != nil {
			return "", err
		}
		projectID = made.ID
	}
	details, err := client.GetProject(ctx, projectID)
	if err != nil {
		return "", err
	}
	for _, s := range details.Services {
		if s.Name == "workspace" {
			return s.ID, nil
		}
	}
	made, err := client.CreateService(ctx, projectID, orkant.CreateServiceRequest{
		Name:      "workspace",
		Image:     orkant.Set("nginx:1.27"),
		Port:      orkant.Set(80),
		Size:      orkant.Set("xs"),
		Public:    orkant.Set(true), // each copy gets an address, which opens with a link
		Copies:    orkant.Set("by_key"),
		MaxCopies: orkant.Set(10),
		MaxAwake:  orkant.Set(5),
		Volumes:   []orkant.CreateServiceRequestVolumesItem{{Name: "home", MountPath: "/home/app"}},
	})
	if err != nil {
		return "", err
	}
	if made.Deployment != nil {
		if _, err := client.WaitForDeployment(ctx, made.Deployment.ID); err != nil {
			return "", err
		}
	}
	return made.ID, nil
}
