# Compose example

This repo exists as a proof of concept for using docker compose.

This is a simple client/server application, with a Svelte frontend and Go backend. They don't really talk to each other much than sending one request, just to make sure they _can_ talk to each other.

Each directory has a `Dockerfile` in it, which provides instructions on how to build the image for the corresponding project. The main thing that we need to worry about is probably just which port is exposed, since the majority of our project will be networking based.

If you want to run one of these individually, navigate to the directory, run `docker build -t {image_name}`, and docker will build the corresponding image. To run, just run `docker run {image_name}` and you should be able to communicate with the application at the given port.

The purpose of the compose file is that the developer _doesn't_ need to do all of this anymore. You simply just need to cd into the directory containing `compose.yml`, and run `docker compose up`. This will start each service listed in the compose file and map their ports according to the "ports" rule, where the first port listed is the one exposed on the host machine, and the second port listed is within the container.
