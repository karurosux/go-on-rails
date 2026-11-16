# Mobile (Flutter)

`gor g mobile` adds a Flutter app (iOS + Android) in `mobile/`, wired to the
same API the React frontend uses. Like everything gor generates, it is plain
code you own — models with hand-written `fromJson`/`toJson`, repositories
over `http`, [flutter_bloc](https://bloclibrary.dev) cubits with explicit
sealed state classes, and Material pages. No codegen, no build_runner.

```bash
gor g mobile                 # flutter create + gor's API client and app shell
gor g resource post title:string body:text published:bool
gor mobile dev               # flutter run, pointed at the gor API
```

Requires [Flutter](https://docs.flutter.dev/get-started/install) on your
PATH (`gor doctor` checks for it).

## What `gor g mobile` creates

```
mobile/
  lib/api/api_client.dart    JSON client; API errors become ApiException
                             carrying the server's {"error": {message, fields}}
  lib/app.dart               app shell + home screen with gor: markers
  lib/main.dart
  test/widget_test.dart
```

`flutter create` runs once for the platform directories; gor then owns the
three `lib/` files above. `--org com.yourcompany` sets the bundle id /
application id prefix (default `com.example`). Dependencies added:
`http`, `flutter_bloc`.

## What resources generate

With `mobile/` present, `gor g resource post ...` also writes:

```
mobile/lib/features/posts/
  post.dart                  Post + PostInput (fromJson / toJson)
  posts_repository.dart      list (page/search/sort) + get/create/update/delete
  posts_cubit.dart           PostsCubit + sealed PostsState (list, pagination, delete)
  post_form_cubit.dart       PostFormCubit + sealed PostFormState (load, submit)
  posts_list_page.dart       search, pull-to-refresh, pagination, FAB to create
  post_detail_page.dart      all fields, edit + delete
  post_form_page.dart        validated form (create and edit)
```

and injects a nav tile into `lib/app.dart` at the `// gor:imports` /
`// gor:nav` markers. `--headless` keeps the model, repository and cubits
and skips the pages/nav; `--api-only` skips mobile generation entirely.

Existing resources (generated before the mobile app) adopt their Dart code
with `gor g sync <resource>`. Schema changes via
`gor g migration add_x_to_posts x:string` regenerate the Dart files the same
way they regenerate sqlc and the web client — files you have hand-edited are
skipped and listed, never clobbered.

## Running against the API

The app reads the API base URL from a compile-time define:

```dart
const apiUrl = String.fromEnvironment('API_URL', defaultValue: 'http://localhost:8080');
```

`gor mobile dev` wraps `flutter run` and picks the right value for the
target device, because each one reaches your machine differently:

| Target | API_URL |
|---|---|
| iOS simulator | `http://localhost:<port>` |
| Android emulator | `http://10.0.2.2:<port>` |
| Physical phone | `http://<your LAN IP>:<port>` (same Wi-Fi) |

Start the API first in another terminal (`gor dev`), then:

```bash
gor mobile dev               # picks the first iOS/Android device
gor mobile dev -d <id>       # a specific device (see `flutter devices`)
gor mobile dev --api-url https://staging.example.com   # override
```

For release builds use Flutter directly, baking in the production URL:

```bash
cd mobile
flutter build ipa       --dart-define=API_URL=https://app.example.com
flutter build appbundle --dart-define=API_URL=https://app.example.com
```

## Field types on mobile

| gor type | Dart type | Form widget |
|---|---|---|
| string | String | TextFormField |
| text | String | TextFormField (multiline) |
| int, bigint | int | TextFormField (number pad) |
| bool | bool | SwitchListTile |
| decimal | String | TextFormField |
| timestamp | DateTime | TextFormField (ISO-8601 text) |
| uuid, references | String | TextFormField |
| file | String (URL) | TextFormField |

## Auth

With `gor g auth`, the mobile app gets a full session flow (in either
order — each generator detects the other and wires both sides):

```
mobile/lib/auth/
  auth_repository.dart   login/register/logout/me; token in the keychain/keystore
  session_cubit.dart     SessionUnknown | SignedOut | SignedIn(user)
  auth_gate.dart         wraps home: login page until signed in
  login_page.dart, register_page.dart, account_page.dart
```

There are no JWTs: the server keeps its one session mechanism and the token
is the same opaque session row the web cookie points at. The mobile client
asks for it with `tokenAuth: true` on login/register, stores it with
`flutter_secure_storage`, and sends it as `Authorization: Bearer <token>`;
`auth.Require`, roles, sliding expiry and sign-out-revokes-the-row all work
identically for both transports. Web browsers keep the httpOnly cookie and
never see a token in the body. A 401 on any request signs the app out and
returns to the login page.

`--protected` resources work on mobile once auth is generated. Apps whose
`internal/auth` predates this feature need it regenerated
(`gor g auth --force` if unedited) — `gor g mobile` warns when it detects
that.

## Limitations

- **file fields** render as a plain URL input; the upload endpoint client is
  not generated yet.
- **realtime** (`--live`) has no Dart SSE client yet; mobile pages refresh
  on navigation and pull-to-refresh.
