// A project with a web service and a Postgres. Safe to run again: it uses what's already there.
// Run it with ORKANT_TOKEN set to a token that may deploy.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	orkant "github.com/SmartAlfred/orkant_iac/go"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	client, err := orkant.New()
	if err != nil {
		return err
	}
	token, err := client.GetToken(ctx)
	if err != nil {
		return err
	}
	if token.Organization == nil {
		return errors.New("this token has no organization")
	}
	projectID, err := project(ctx, client, token.Organization.ID, "shop")
	if err != nil {
		return err
	}
	details, err := client.GetProject(ctx, projectID)
	if err != nil {
		return err
	}
	services := map[string]string{}
	for _, s := range details.Services {
		services[s.Name] = s.ID
	}

	if services["web"] == "" {
		web, err := client.CreateService(ctx, projectID, orkant.CreateServiceRequest{
			Name:   "web",
			Image:  orkant.Set("nginx:1.27"),
			Port:   orkant.Set(80),
			Public: orkant.Set(true),
		})
		if err != nil {
			return err
		}
		services["web"] = web.ID
		if web.Deployment != nil {
			if _, err := client.WaitForDeployment(ctx, web.Deployment.ID); err != nil {
				return err
			}
		}
	}
	if services["postgres"] == "" {
		db, err := client.CreateDatabase(ctx, projectID, orkant.CreateDatabaseRequest{Engine: "postgres", Name: orkant.Set("postgres")})
		if err != nil {
			return err
		}
		if _, err := client.Tools.ConnectDatabase(ctx, orkant.ConnectDatabaseInput{DatabaseID: db.ID, ServiceID: services["web"]}); err != nil {
			return err
		}
	}

	web, err := client.GetService(ctx, services["web"])
	if err != nil {
		return err
	}
	if web.URL != nil {
		fmt.Println(*web.URL)
	}
	return nil
}

// project is the id of the project with this name, made if it isn't there.
func project(ctx context.Context, client *orkant.Client, organizationID, name string) (string, error) {
	projects, err := client.ListProjects(ctx, organizationID)
	if err != nil {
		return "", err
	}
	for _, p := range projects.Data {
		if p.Name == name {
			return p.ID, nil
		}
	}
	made, err := client.CreateProject(ctx, organizationID, orkant.CreateProjectRequest{Name: orkant.Set(name)})
	if err != nil {
		return "", err
	}
	return made.ID, nil
}
