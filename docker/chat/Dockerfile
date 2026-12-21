# Teamchat: a stand-in for the team's chat tool (episode 43). It takes
# messages on Slack-style webhooks and shows them; nothing leaves this
# computer.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /teamchat .

FROM scratch
COPY --from=build /teamchat /teamchat
EXPOSE 8080
ENTRYPOINT ["/teamchat"]
