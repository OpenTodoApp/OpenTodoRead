package server

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// way says how a route's feature is reached besides the app: the MCP tool and the otr command that do the same, or
// why it is the app's alone. Every feature of Read is on the API, MCP and the CLI (AGENTS.md), so a route with
// neither a tool and a command nor a reason is a gap: gap names what is missing, until it is closed.
type way struct {
	mcp, cli string // tools of mcpTools, separated by spaces; an otr command, with its flag if it takes one
	only     string // why the app alone does it: a secret, the browser, signing in
	gap      string // what is still missing
}

// maxGaps only goes down: close a gap, then lower it.
const maxGaps = 9

// ways is every /api/v1 route, by its pattern (finding M9 of docs/review/2026-12-21-architecture-review.md).
var ways = map[string]way{
	// Signing in, the account and secrets: a person in the app, never a token.
	"GET /api/v1/status":               {only: "who is signed in: the app asks at start, otr whoami prints it, an MCP client is signed in by its token"},
	"POST /api/v1/setup":               {only: "the account is made once, in the browser, with the code in the log"},
	"POST /api/v1/signin":              {only: "signing in makes a browser session"},
	"POST /api/v1/signout":             {only: "ends a browser session"},
	"GET /api/v1/oidc/start":           {only: "signing in makes a browser session"},
	"GET /api/v1/oidc/callback":        {only: "signing in makes a browser session"},
	"POST /api/v1/oidc/confirm":        {only: "signing in makes a browser session"},
	"POST /api/v1/oidc/app":            {only: "signing in makes a browser session"},
	"POST /api/v1/oidc/connect":        {only: "changes how the person signs in, with their password"},
	"POST /api/v1/oidc/disconnect":     {only: "changes how the person signs in, with their password"},
	"POST /api/v1/password":            {only: "changes the password"},
	"PATCH /api/v1/me":                 {only: "the person's own name"},
	"PUT /api/v1/me/email":             {only: "changes the address the person signs in with, with their password"},
	"PUT /api/v1/me/face":              {only: "how the app draws the person"},
	"PUT /api/v1/me/picture":           {only: "how the app draws the person"},
	"GET /api/v1/me/picture":           {only: "the person's photo, for the app"},
	"POST /api/v1/demo":                {only: "the public demo's visitors"},
	"GET /api/v1/tokens":               {only: "tokens are made and revoked by the person"},
	"POST /api/v1/tokens":              {only: "tokens are made and revoked by the person"},
	"DELETE /api/v1/tokens/{id}":       {only: "tokens are made and revoked by the person"},
	"GET /api/v1/ai":                   {only: "the AI's address and model sit beside its key"},
	"PUT /api/v1/ai":                   {only: "sets the AI's key"},
	"DELETE /api/v1/ai":                {only: "removes the AI's key"},
	"POST /api/v1/ai/test":             {only: "tries the AI's key"},
	"POST /api/v1/ai/try":              {only: "tries an AI's key before saving it"},
	"GET /api/v1/sound":                {only: "the services' addresses for the settings; transcript_state, sound_state and otr name the model"},
	"PUT /api/v1/sound":                {only: "sets a service's key, and where sound is sent"},
	"POST /api/v1/sound/try":           {only: "tries a service's key"},
	"POST /api/v1/search/try":          {only: "tries an external model's key"},
	"PUT /api/v1/opentodo":             {only: "links OpenTodo with a token of the person's"},
	"DELETE /api/v1/opentodo":          {only: "unlinks OpenTodo"},
	"POST /api/v1/opentodo/try":        {only: "tries an OpenTodo token"},
	"POST /api/v1/services/{name}/try": {only: "tries a token or a password of the person's"},
	"PUT /api/v1/services/{name}":      {only: "connects a service with a token or a password of the person's, and says where what they keep goes"},
	"DELETE /api/v1/services/{name}":   {only: "disconnects a service"},
	"PUT /api/v1/mail":                 {only: "connects a mailbox with its password"},
	"DELETE /api/v1/mail":              {only: "disconnects the mailbox"},
	"GET /api/v1/mail/server":          {only: "finds the mail server while connecting, in the app"},
	"GET /api/v1/mail/folders":         {only: "lists folders while connecting, in the app"},
	"GET /api/v1/backups/{name}":       {only: "a backup holds every secret: downloaded by a person"},
	"GET /api/v1/watchers/key":         {only: "the key that signs hooks is a secret"},
	"POST /api/v1/watchers/key":        {only: "the key that signs hooks is a secret"},
	"GET /api/v1/image":                {only: "images for the browser, through the server"},
	"GET /api/v1/items/{id}/audio":     {only: "an episode's sound for the browser, through the server; a script has its address in enclosureUrl"},
	"GET /api/v1/stories/{id}":         {only: "a story's articles, for the app's list; agents read them through get_edition"},

	// Sources.
	"GET /api/v1/sources":               {mcp: "list_sources source_care", cli: "sources"},
	"POST /api/v1/sources":              {mcp: "follow_source", cli: "add"},
	"POST /api/v1/sources/preview":      {mcp: "preview_source", cli: "preview"},
	"POST /api/v1/sources/look":         {mcp: "preview_sources", cli: "preview -file"},
	"POST /api/v1/sources/many":         {mcp: "follow_sources", cli: "add -file"},
	"POST /api/v1/sources/{id}/mend":    {mcp: "mend_source", cli: "sources -mend"},
	"GET /api/v1/sources/folders":       {mcp: "propose_folders", cli: "sources -tidy"},
	"GET /api/v1/sources/starters":      {mcp: "starter_sources", cli: "starters"},
	"POST /api/v1/sources/bulk":         {mcp: "change_sources", cli: "sources -folder|-every|-weight|-pages|-proxy|-notify|-archive|-unfollow"},
	"PATCH /api/v1/sources/{id}":        {mcp: "change_sources", cli: "sources -folder"},
	"DELETE /api/v1/sources/{id}":       {mcp: "change_sources", cli: "sources -unfollow"},
	"PUT /api/v1/sources/{id}/every":    {mcp: "change_sources", cli: "sources -every"},
	"PUT /api/v1/sources/{id}/login":    {mcp: "set_source_login", cli: "sources -login"},
	"DELETE /api/v1/sources/{id}/login": {mcp: "set_source_login", cli: "sources -no-login"},
	"POST /api/v1/discover":             {mcp: "find_sources", cli: "find"},
	"POST /api/v1/discover/refused":     {mcp: "refuse_site", cli: "find -refuse"},
	"GET /api/v1/discover/engine":       {only: "the search engine sits beside its key"},
	"PUT /api/v1/discover/engine":       {only: "sets the search engine's key"},
	"DELETE /api/v1/discover/engine":    {only: "removes the search engine's key"},
	"POST /api/v1/discover/engine/try":  {only: "tries a search engine's key"},
	"GET /api/v1/sources/follows":       {mcp: "list_follows", cli: "follows"},
	"POST /api/v1/sources/follows":      {mcp: "follow_follows", cli: "follows -only"},
	"PUT /api/v1/sources/order":         {mcp: "arrange_sources", cli: "sources -arrange"},
	"POST /api/v1/sources/refresh":      {cli: "fetch", gap: "an MCP tool to fetch now"},
	"POST /api/v1/sources/{id}/refresh": {cli: "fetch", gap: "an MCP tool to fetch now"},
	"GET /api/v1/fetching":              {gap: "the server's default interval on MCP and the CLI"},
	"PUT /api/v1/fetching":              {gap: "the server's default interval on MCP and the CLI"},
	"GET /api/v1/opml":                  {gap: "OPML export and import on the CLI"},
	"POST /api/v1/opml":                 {mcp: "preview_sources follow_sources", cli: "add -file"},

	// Articles.
	"GET /api/v1/items":                        {mcp: "list_articles", cli: "list"},
	"GET /api/v1/items/months":                 {mcp: "list_months", cli: "list -months"},
	"PUT /api/v1/items/order":                  {mcp: "set_list_order", cli: "list -remember"},
	"GET /api/v1/items/{id}":                   {mcp: "read_article", cli: "read"},
	"POST /api/v1/items/{id}/page":             {mcp: "read_article full_text", cli: "read -page"},
	"DELETE /api/v1/items/{id}/page":           {mcp: "full_text", cli: "read -feed"},
	"GET /api/v1/items/{id}/sound":             {mcp: "sound_state", cli: "sound"},
	"POST /api/v1/items/{id}/sound":            {mcp: "make_sound", cli: "sound -make"},
	"DELETE /api/v1/items/{id}/sound":          {mcp: "make_sound", cli: "sound -remove"},
	"GET /api/v1/items/{id}/transcript":        {mcp: "transcript_state", cli: "transcript"},
	"POST /api/v1/items/{id}/transcript":       {mcp: "write_transcript", cli: "transcript -write"},
	"DELETE /api/v1/items/{id}/transcript":     {mcp: "write_transcript", cli: "transcript -stop"},
	"GET /api/v1/queue":                        {mcp: "list_queue", cli: "queue"},
	"POST /api/v1/queue":                       {mcp: "change_queue", cli: "queue"},
	"PUT /api/v1/queue":                        {mcp: "change_queue", cli: "queue -clear"},
	"DELETE /api/v1/queue/{id}":                {mcp: "change_queue", cli: "queue -remove"},
	"POST /api/v1/queue/fill":                  {mcp: "change_queue", cli: "queue -fill"},
	"GET /api/v1/offline":                      {only: "what the app copies to the device to read without a network; a script takes the same articles with otr read and otr export"},
	"PATCH /api/v1/items/{id}":                 {mcp: "mark_read read_later set_episode_position set_reading_place", cli: "mark"},
	"POST /api/v1/items/read":                  {mcp: "mark_read", cli: "mark"},
	"GET /api/v1/items/ids":                    {mcp: "change_articles", cli: "change -preview"},
	"POST /api/v1/items/bulk":                  {mcp: "change_articles", cli: "change"},
	"POST /api/v1/items/bulk/undo":             {mcp: "change_articles", cli: "change -undo"},
	"GET /api/v1/items/{id}/changes":           {mcp: "article_changes", cli: "read -changes"},
	"GET /api/v1/items/{id}/similar":           {mcp: "similar_articles", gap: "similar articles on the CLI"},
	"POST /api/v1/items/{id}/summary":          {mcp: "summarize_article", cli: "summary"},
	"POST /api/v1/items/{id}/translation":      {mcp: "translate_article", cli: "translate"},
	"POST /api/v1/passage":                     {mcp: "explain_passage", cli: "explain"},
	"GET /api/v1/ai/wait":                      {mcp: "get_ai_wait", cli: "wait"},
	"PUT /api/v1/ai/wait":                      {mcp: "set_ai_wait", cli: "wait"},
	"GET /api/v1/summary/prompt":               {mcp: "get_summary_prompt", cli: "summary"},
	"PUT /api/v1/summary/prompt":               {mcp: "set_summary_prompt", cli: "summary -prompt"},
	"PUT /api/v1/items/{id}/labels/{label}":    {mcp: "label_articles", cli: "label"},
	"DELETE /api/v1/items/{id}/labels/{label}": {mcp: "label_articles", cli: "label"},
	"GET /api/v1/labels":                       {mcp: "list_labels", cli: "labels"},
	"POST /api/v1/items/{id}/ai-labels":        {mcp: "collect_articles", cli: "collect"},
	"DELETE /api/v1/items/{id}/ai-labels":      {mcp: "collect_articles", cli: "collect -undo"},
	"POST /api/v1/labels":                      {mcp: "change_collection", cli: "labels -make"},
	"PUT /api/v1/labels":                       {mcp: "change_collection", cli: "labels -arrange"},
	"PATCH /api/v1/labels/{label}":             {mcp: "change_collection", cli: "labels -rename|-hue"},
	"DELETE /api/v1/labels/{label}":            {mcp: "change_collection", cli: "labels -remove"},
	"GET /api/v1/labels/suggested":             {mcp: "suggest_collections", cli: "tidy"},
	"GET /api/v1/tidy":                         {mcp: "suggest_collections", cli: "tidy"},
	"POST /api/v1/labels/{label}/keep":         {mcp: "keep_label", cli: "labels -keep"},
	"GET /api/v1/labels/{label}/feed":          {mcp: "collection_feed", cli: "share"},
	"PUT /api/v1/labels/{label}/feed":          {mcp: "share_collection", cli: "share"},
	"DELETE /api/v1/labels/{label}/feed":       {mcp: "share_collection", cli: "share -stop"},
	"POST /api/v1/labels/{label}/feed/renew":   {mcp: "share_collection", cli: "share -renew"},
	"GET /api/v1/entities":                     {mcp: "list_entities", cli: "atlas"},
	"GET /api/v1/entities/{id}":                {mcp: "atlas", cli: "atlas"},
	"POST /api/v1/ask":                         {mcp: "ask_articles", cli: "ask"},
	"GET /api/v1/edition":                      {mcp: "get_edition", cli: "edition"},
	"POST /api/v1/edition/done":                {cli: "edition", gap: "finishing an edition on MCP"},

	// Rules and suggestions.
	"GET /api/v1/rules":                {mcp: "list_rules", cli: "rules"},
	"POST /api/v1/rules":               {mcp: "add_rule", cli: "rules"},
	"PATCH /api/v1/rules/{id}":         {mcp: "change_rule", cli: "rules"},
	"DELETE /api/v1/rules/{id}":        {mcp: "remove_rule", cli: "rules"},
	"POST /api/v1/rules/preview":       {mcp: "preview_rule", cli: "rules"},
	"POST /api/v1/rules/draft":         {mcp: "add_rule", cli: "rules -say"},
	"GET /api/v1/mutes":                {mcp: "list_muted", cli: "mute"},
	"POST /api/v1/mutes":               {mcp: "mute_subject", cli: "mute"},
	"POST /api/v1/mutes/preview":       {mcp: "preview_mute", cli: "mute -preview"},
	"DELETE /api/v1/mutes/{id}":        {mcp: "end_mute", cli: "mute -end"},
	"GET /api/v1/suggestions":          {mcp: "rule_suggestions", cli: "rules"},
	"POST /api/v1/suggestions/dismiss": {mcp: "dismiss_suggestion", cli: "rules"},

	// Watchers.
	"GET /api/v1/watchers":            {mcp: "list_watchers", cli: "watch"},
	"POST /api/v1/watchers":           {mcp: "watch", cli: "watch"},
	"PATCH /api/v1/watchers/{id}":     {mcp: "change_watcher", cli: "watch -notify, -web"},
	"DELETE /api/v1/watchers/{id}":    {cli: "watch", gap: "removing a watcher on MCP"},
	"POST /api/v1/watchers/{id}/seen": {mcp: "watcher_news", cli: "watch"},

	"GET /api/v1/push":                 {mcp: "list_watchers", cli: "watch -devices"},
	"PUT /api/v1/push/device":          {only: "a browser allows itself to be notified"},
	"DELETE /api/v1/push/devices/{id}": {only: "a browser is allowed and removed by the person"},
	"POST /api/v1/push/test":           {only: "tries the notifications of the browser in use"},

	// The memory.
	"GET /api/v1/memory":                 {mcp: "search_memory", cli: "memory"},
	"POST /api/v1/files":                 {mcp: "save_document", cli: "later"},
	"GET /api/v1/items/{id}/file":        {mcp: "read_article", cli: "read -o"},
	"POST /api/v1/saved":                 {mcp: "save_for_later", cli: "later"},
	"POST /api/v1/memory":                {mcp: "keep_articles keep_page", cli: "keep"},
	"GET /api/v1/memory/{id}":            {mcp: "read_kept", cli: "kept"},
	"PATCH /api/v1/memory/{id}":          {mcp: "place_kept", cli: "place"},
	"DELETE /api/v1/memory/{id}":         {mcp: "change_articles", cli: "change forget"},
	"GET /api/v1/memory/categories":      {mcp: "list_categories", cli: "categories"},
	"GET /api/v1/memory/import":          {mcp: "import_links", cli: "import"},
	"POST /api/v1/memory/import":         {mcp: "import_links import_highlights", cli: "import"},
	"POST /api/v1/memory/import/preview": {mcp: "import_links import_highlights", cli: "import -preview"},
	"POST /api/v1/memory/import/parts":   {mcp: "import_links import_highlights", cli: "import"},
	"PUT /api/v1/memory/{id}/page":       {mcp: "share_kept", cli: "share -kept"},
	"DELETE /api/v1/memory/{id}/page":    {mcp: "share_kept", cli: "share -kept"},
	"GET /api/v1/memory/export":          {mcp: "export_memory", cli: "export"},
	"POST /api/v1/memory/order":          {mcp: "order_memory", cli: "order"},
	"GET /api/v1/memory/echoes":          {mcp: "memory_echoes", cli: "echoes"},
	"GET /api/v1/memory/given-back":      {mcp: "highlights_of_today", cli: "highlights"},
	"GET /api/v1/sitting":                {mcp: "prepare_sitting", cli: "sitting"},
	"GET /api/v1/halfway":                {mcp: "halfway", cli: "halfway"},
	"GET /api/v1/explore":                {mcp: "explore", cli: "explore"},
	"GET /api/v1/pins":                   {mcp: "list_pins", cli: "pins"},
	"PUT /api/v1/pins":                   {mcp: "set_pins", cli: "pins -pin"},
	"GET /api/v1/memory/{id}/related":    {mcp: "related_kept", cli: "kept"},
	"POST /api/v1/memory/ask":            {mcp: "what_do_i_know", cli: "know"},
	"GET /api/v1/items/{id}/known":       {mcp: "known_of_article", cli: "know"},
	"POST /api/v1/memory/{id}/marks":     {mcp: "highlight", cli: "highlight"},
	"PATCH /api/v1/marks/{id}":           {mcp: "change_highlight", cli: "highlights -soon"},
	"DELETE /api/v1/marks/{id}":          {mcp: "change_highlight", cli: "highlights -rm"},

	// The five of today.
	"POST /api/v1/widget/key":            {only: "the phone app's widget; get_today and otr today give the five"},
	"GET /api/v1/widget/today":           {only: "the phone app's widget; get_today and otr today give the five"},
	"GET /api/v1/widget/news":            {only: "the phone app, for what it notifies"},
	"DELETE /api/v1/widget/key":          {only: "the phone app's widget"},
	"GET /api/v1/today":                  {mcp: "get_today", cli: "today"},
	"GET /api/v1/fronts":                 {mcp: "list_front_pages", cli: "front"},
	"POST /api/v1/fronts":                {mcp: "change_front_page", cli: "front -add"},
	"POST /api/v1/fronts/preview":        {mcp: "change_front_page", cli: "front -preview"},
	"GET /api/v1/fronts/{id}":            {mcp: "front_page", cli: "front ID"},
	"PATCH /api/v1/fronts/{id}":          {mcp: "change_front_page", cli: "front -change"},
	"DELETE /api/v1/fronts/{id}":         {mcp: "remove_front_page", cli: "front -rm"},
	"POST /api/v1/fronts/{id}/more":      {mcp: "front_page", cli: "front ID -more"},
	"GET /api/v1/tables":                 {mcp: "list_tables", cli: "table"},
	"POST /api/v1/tables":                {mcp: "change_table", cli: "table -new"},
	"GET /api/v1/tables/{id}":            {mcp: "read_table", cli: "table ID"},
	"PATCH /api/v1/tables/{id}":          {mcp: "change_table", cli: "table ID -note"},
	"DELETE /api/v1/tables/{id}":         {mcp: "remove_table", cli: "table -rm"},
	"POST /api/v1/tables/{id}/cards":     {mcp: "change_table", cli: "table ID -lay"},
	"POST /api/v1/tables/{id}/arrange":   {mcp: "change_table", cli: "table ID -arrange"},
	"GET /api/v1/tables/{id}/offers":     {mcp: "read_table", cli: "table ID -offers"},
	"GET /api/v1/tables/{id}/draft":      {mcp: "read_table", cli: "table ID -text"},
	"GET /api/v1/tables/{id}/text":       {mcp: "read_table", cli: "table ID -text"},
	"PUT /api/v1/today":                  {mcp: "pick_today", cli: "today"},
	"POST /api/v1/today/again":           {mcp: "today_candidates", cli: "today"},
	"POST /api/v1/today/skip-rest":       {mcp: "skip_rest", cli: "today -skip-rest"},
	"GET /api/v1/today/prompt":           {mcp: "get_pick_prompt", cli: "today"},
	"PUT /api/v1/today/prompt":           {mcp: "set_pick_prompt", cli: "today"},
	"POST /api/v1/today/prompt/try":      {mcp: "try_pick_prompt", cli: "today -try"},
	"POST /api/v1/today/prompt/draft":    {mcp: "draft_pick_prompt", cli: "today -draft"},
	"GET /api/v1/today/feedback":         {mcp: "list_corrections", cli: "today"},
	"POST /api/v1/today/feedback/{id}":   {mcp: "correct_pick", cli: "today -more|-less"},
	"DELETE /api/v1/today/feedback/{id}": {gap: "taking back a correction on MCP and the CLI"},
	"GET /api/v1/today/ideas":            {mcp: "pick_proposals", cli: "today -proposals"},
	"POST /api/v1/today/ideas/{key}":     {mcp: "answer_pick_proposal", cli: "today -accept"},
	"GET /api/v1/today/how":              {mcp: "how_five_are_chosen", cli: "today -how"},
	"PUT /api/v1/today/signals":          {mcp: "weigh_signals", cli: "today -weigh"},

	// How it looks.
	"GET /api/v1/appearance":                {mcp: "appearance", cli: "theme"},
	"PATCH /api/v1/appearance":              {mcp: "set_appearance", cli: "theme"},
	"POST /api/v1/appearance/themes":        {mcp: "add_theme", cli: "theme -file"},
	"DELETE /api/v1/appearance/themes/{id}": {mcp: "remove_theme", cli: "theme -rm"},

	// OpenTodo, mail, search, the server.
	"GET /api/v1/services":                {mcp: "list_services", cli: "services"},
	"PUT /api/v1/services/{name}/choices": {mcp: "set_service_choices", cli: "services"},
	"POST /api/v1/services/{name}/send":   {mcp: "send_to_service", cli: "services -sync"},
	"GET /api/v1/opentodo":                {mcp: "opentodo_link", cli: "opentodo"},
	"PUT /api/v1/opentodo/choices":        {mcp: "set_opentodo_choices", cli: "opentodo"},
	"POST /api/v1/opentodo/sync":          {mcp: "sync_opentodo", cli: "opentodo -sync"},
	"GET /api/v1/opentodo/projects":       {only: "choosing where tasks go, while linking in the app"},
	"GET /api/v1/opentodo/apps":           {only: "the way from one app to another in the sidebar; opentodo_link gives the address of OpenTodo, which has the list"},
	"GET /api/v1/items/{id}/opentodo":     {mcp: "opentodo_link", cli: "opentodo"},
	"POST /api/v1/items/{id}/opentodo":    {mcp: "send_to_opentodo", cli: "opentodo"},
	"GET /api/v1/mail":                    {mcp: "mail_newsletters", cli: "mail"},
	"POST /api/v1/mail/address":           {mcp: "newsletter_address", cli: "mail -address new"},
	"DELETE /api/v1/mail/address":         {mcp: "newsletter_address", cli: "mail -address off"},
	"POST /api/v1/mail/check":             {mcp: "check_mail", cli: "mail -check"},
	"POST /api/v1/mail/senders":           {mcp: "follow_newsletters", cli: "mail"},
	"GET /api/v1/search":                  {mcp: "search_model", cli: "search"},
	"PUT /api/v1/search":                  {mcp: "set_search_model", cli: "search -use"},
	"GET /api/v1/backups":                 {mcp: "list_backups", cli: "backups"},
	"POST /api/v1/backups":                {mcp: "make_backup", cli: "backup"},
	"GET /api/v1/health":                  {mcp: "server_health", cli: "health"},
	"GET /api/v1/atlas":                   {mcp: "atlas", cli: "atlas"},
	"GET /api/v1/atlas/{id}":              {mcp: "atlas", cli: "atlas"},
	"PATCH /api/v1/atlas/{id}":            {mcp: "change_name", cli: "atlas"},
	"GET /api/v1/galaxy":                  {only: "every article's place, for the app to draw; article_themes and otr galaxy give the themes and their articles"},
	"GET /api/v1/galaxy/search":           {only: "which stars the app lights; list_articles, ask_articles and search_memory search"},
	"GET /api/v1/galaxy/articles":         {only: "what a list says of the stars the app is close to; list_articles and otr list give articles"},
	"GET /api/v1/galaxy/close":            {mcp: "article_themes", cli: "galaxy"},
	"GET /api/v1/galaxy/sources":          {mcp: "source_map", cli: "galaxy"},
	"GET /api/v1/galaxy/themes":           {mcp: "article_themes", cli: "galaxy"},
	"GET /api/v1/galaxy/themes/{id}":      {mcp: "article_themes", cli: "galaxy"},
	"GET /api/v1/stats":                   {mcp: "reading_stats", cli: "stats"},
	"PUT /api/v1/stats/prices":            {mcp: "set_ai_prices", cli: "stats"},
}

func TestEveryFeatureHasEveryWay(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	tools := map[string]bool{}
	for _, tool := range mcpTools {
		tools[tool["name"].(string)] = true
	}
	otr, err := os.ReadFile("../../cmd/otr/main.go")
	if err != nil {
		t.Fatal(err)
	}
	commands := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\tcase ((?:"[a-z]+",? ?)+):`).FindAllStringSubmatch(string(otr), -1) {
		for _, c := range regexp.MustCompile(`"([a-z]+)"`).FindAllStringSubmatch(m[1], -1) {
			commands[c[1]] = true
		}
	}
	// A command with a file of its own is handed on before the flags are read.
	for _, c := range regexp.MustCompile(`(?m)^\tif cmd == "([a-z]+)" \{\n\t\treturn`).FindAllStringSubmatch(string(otr), -1) {
		commands[c[1]] = true
	}
	var gaps []string
	seen := map[string]bool{}
	for _, r := range s.routes {
		if !strings.Contains(r.pattern, " /api/v1/") || r.pattern == "GET /api/v1/openapi.json" {
			continue
		}
		seen[r.pattern] = true
		w, ok := ways[r.pattern]
		switch {
		case !ok:
			t.Errorf("%s: say in ways (parity_test.go) which MCP tool and otr command do the same, or why only the app does", r.pattern)
			continue
		case w.only == "" && w.gap == "" && (w.mcp == "" || w.cli == ""):
			t.Errorf("%s: an MCP tool and an otr command, or a reason, or a gap", r.pattern)
		case w.only != "" && (w.mcp != "" || w.cli != ""):
			t.Errorf("%s: app only, yet a tool or a command", r.pattern)
		}
		for _, tool := range strings.Fields(w.mcp) {
			if !tools[tool] {
				t.Errorf("%s: no MCP tool %q", r.pattern, tool)
			}
		}
		if c, _, _ := strings.Cut(w.cli, " "); c != "" && !commands[c] {
			t.Errorf("%s: no otr command %q", r.pattern, c)
		}
		if w.gap != "" && !slices.Contains(gaps, w.gap) {
			gaps = append(gaps, w.gap)
		}
	}
	for p := range ways {
		if !seen[p] {
			t.Errorf("%s is in ways but is no route", p)
		}
	}
	for tool := range tools {
		used := false
		for _, w := range ways {
			used = used || slices.Contains(strings.Fields(w.mcp), tool)
		}
		if !used && tool != "opentodoread" {
			t.Errorf("MCP tool %s does what no route does: name it in ways", tool)
		}
	}
	slices.Sort(gaps)
	if len(gaps) > maxGaps {
		t.Errorf("%d gaps, at most %d: a new feature comes with its tool and its command", len(gaps), maxGaps)
	}
	t.Logf("%d gaps:\n- %s", len(gaps), strings.Join(gaps, "\n- "))
}
