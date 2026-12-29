# Your account

Read belongs to one person: you. In **Settings › Account** you change your name, your picture, and the email address and password you sign in with.

## Your picture

Press **Change** beside your picture. **Initials and drawings** has your initials and five drawings, in the colour you choose. **A photo** takes an image from your device: drag it under the round window, and make it larger with **Zoom**. Only the square you see is sent, without the place or date the file may carry. It stays on your server.

## The language

Read speaks English, Italian, Ukrainian and Russian, in the first of them your device asks for. **Interface language** chooses another one, for this device only; **Device language** goes back. This guide is in English and Italian.

## Your email address

It is what you sign in with, so changing it asks for your password. Read sends no mail to check the new address: read it again before you save.

- The devices already signed in stay signed in. If you wrote the address wrong, change it again from one of them.
- Your tokens and the other RSS apps go on as before.

## Your own provider

If your server has an OpenID Connect provider, such as Authentik or Keycloak, **Sign in with** and its name is under your password. Press **Connect**, write your password, and sign in there. From then on the sign-in page has the same button, and only the account you connected can come in.

- Whoever runs the server can turn the password off. While the provider is connected, only it signs you in.
- **Disconnect** asks for your password, which you then sign in with, and signs your other devices out.
- Signing out of Read does not sign you out of the provider. On a computer that is not yours, do both.
- A new password does not disconnect the provider. If somebody else knew the old one, look at who is connected, and disconnect who is not you.
- The phone apps open the provider in the phone's browser, ask you to confirm and come back signed in. Connect it in a browser first.

To give your server a provider, see [Installing Read](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/install.md#sign-in-with-your-own-provider).

## If you cannot sign in

On the computer that runs Read, `opentodoread reset-password` prints your email address and a new password, and disconnects your provider. See [Installing Read](https://github.com/OpenTodoApp/OpenTodoRead/blob/main/docs/install.md).
