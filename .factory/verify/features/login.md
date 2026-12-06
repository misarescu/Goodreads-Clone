# Login and register (flag `login`)

Only when the `login` feature flag is on. With it off the app has no sign-in and shows the **User** drop-down instead.

## Journey 1: register and sign out [writes]

1. Open `/` with no stored session.
2. Expect the **Sign in** heading, "Username" and "Password" fields, a "Sign in" button and a "Register" link. No top bar or navigation.
3. Click "Register". Expect **Create an account** with "Username", "Password" and "Confirm password" fields and a "Sign in" link.
4. Enter a username prefixed `verify-<date>` and a password, and a different confirmation. Click "Register".
5. Expect the inline error "Passwords do not match."
6. Fix the confirmation and click "Register".
7. Expect the app: top bar with "Goodreads", the search box and a **Sign out** button; no **User** drop-down.
8. Click "Sign out". Expect the **Sign in** page.

## Journey 2: sign in [read-only]

1. On the **Sign in** page, click "Sign in" with empty fields. Expect "Username is required." and "Password is required."
2. Enter a wrong password. Expect the red alert "Invalid username or password."
3. Enter the right credentials. Expect the app with the **Sign out** button. Reloading the page keeps you signed in.

## Journey 3: change password from Settings [read-only]

1. Signed in, click **Settings** in the navigation (only shown when signed in). Expect the **Settings** heading, "Signed in as" with your username, and "Current password", "New password" and "Confirm new password" fields.
2. Click "Change password" with empty fields. Expect "Current password is required." and "New password is required."
3. Enter a different confirmation. Expect "Passwords do not match."
4. Enter a wrong current password with a matching new one. Expect the red alert from the server (wrong password).
