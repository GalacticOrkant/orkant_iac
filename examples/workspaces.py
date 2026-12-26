"""A container of its own for each user: one service, and a copy of it per user id. Safe to run again.

Run it with ORKANT_TOKEN set to a token that may deploy: ORKANT_USER is the user it opens a copy for.
"""

import os

from orkant_iac import Orkant

user = os.environ.get("ORKANT_USER", "anna")

with Orkant() as orkant:
    organization = orkant.get_token()["organization"]
    assert organization, "This token has no organization"

    projects = orkant.list_projects(organization["id"])["data"]
    project_id = next((p["id"] for p in projects if p["name"] == "workspaces"), None)
    if project_id is None:
        project_id = orkant.create_project(organization["id"], name="workspaces")["id"]

    workspace_id = next((s["id"] for s in orkant.get_project(project_id)["services"] if s["name"] == "workspace"), None)
    if workspace_id is None:
        made = orkant.create_service(
            project_id,
            name="workspace",
            image="nginx:1.27",
            port=80,
            size="xs",
            public=True,  # each copy gets an address, which opens with a link
            copies="by_key",
            max_copies=10,
            max_awake=5,
            volumes=[{"name": "home", "mount_path": "/home/app"}],
        )
        if made["deployment"]:
            orkant.wait_for_deployment(made["deployment"]["id"])
        workspace_id = made["id"]

    orkant.put_copy(workspace_id, user)
    orkant.start_copy(workspace_id, user)
    # Only once you know who's asking: whoever has the link gets in.
    print(orkant.link_copy(workspace_id, user, path="/")["url"])
