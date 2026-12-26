"""A project with a web service and a Postgres. Safe to run again: it uses what's already there.

Run it with ORKANT_TOKEN set to a token that may deploy.
"""

from orkant_iac import Orkant

with Orkant() as orkant:
    organization = orkant.get_token()["organization"]
    assert organization, "This token has no organization"

    projects = orkant.list_projects(organization["id"])["data"]
    project_id = next((p["id"] for p in projects if p["name"] == "shop"), None)
    if project_id is None:
        project_id = orkant.create_project(organization["id"], name="shop")["id"]

    services = {s["name"]: s["id"] for s in orkant.get_project(project_id)["services"]}
    if "web" not in services:
        web = orkant.create_service(project_id, name="web", image="nginx:1.27", port=80, public=True)
        services["web"] = web["id"]
        if web["deployment"]:
            orkant.wait_for_deployment(web["deployment"]["id"])
    if "postgres" not in services:
        db = orkant.create_database(project_id, engine="postgres", name="postgres")
        orkant.tools.connect_database(database_id=db["id"], service_id=services["web"])

    print(orkant.get_service(services["web"])["url"])
