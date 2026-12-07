# Login and register (flag `login`)

Only when the `login` feature flag is on. With it off the app has no sign-in and shows the **User** drop-down instead.

## Journey 1: the app is reachable and shows Sign in [read-only, no credential]

The simplest journey; it needs no credential.

1. Open `/` with no stored session.
2. Expect the **Sign in** heading, "Username" and "Password" fields, a "Sign in" button and a "Register" link. No top bar or navigation.
3. Click "Sign in" with empty fields. Expect "Username is required." and "Password is required."

## Journey 2: register and sign out [writes]

1. Open `/` with no stored session.
2. Click "Register". Expect **Create an account** with "Username", "Password" and "Confirm password" fields and a "Sign in" link.
3. Enter a username prefixed `verify-<date>` and a password, and a different confirmation. Click "Register".
4. Expect the inline error "Passwords do not match."
5. Fix the confirmation and click "Register".
6. Expect the app: top bar with "Goodreads", the search box and a **Sign out** button; no **User** drop-down.
7. Click "Sign out". Expect the **Sign in** page.

## Journey 3: sign in [read-only, needs credential]

Needs `$GOODREADS_USER` and `$GOODREADS_PASSWORD` typed into the page. If your browser tool cannot read them, report this journey as skipped (not failed) and never paste the values into tool calls.

1. On the **Sign in** page, enter a wrong password. Expect the red alert "Invalid username or password."
2. Enter the right credentials (or, per README "Data for shelf journeys", sign in through the API and reuse the token as `gr_token` in the browser; that counts as covering this step). Expect the app with the **Sign out** button. Reloading the page keeps you signed in.

## Journey 4: change password from Settings [read-only, needs credential]

1. Signed in, click **Settings** in the navigation (only shown when signed in). Expect the **Settings** heading, "Signed in as" with your username, and "Current password", "New password" and "Confirm new password" fields.
2. Click "Change password" with empty fields. Expect "Current password is required." and "New password is required."
3. Enter a different confirmation. Expect "Passwords do not match."
4. Enter a wrong current password with a matching new one. Expect the red alert from the server (wrong password).
