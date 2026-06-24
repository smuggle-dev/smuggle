package main

import (
	"context"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/deviceauth"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/spf13/cobra"
)

func loginCmd() *cobra.Command {
	var remote, email string
	var register, browser bool
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate your account on this device",
		Long:  "Logs in with email + password, or --browser for the device flow. To unlock\ndecryption on a new device, run `smuggle unlock` with your recovery key after.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			if browser {
				return doBrowserLogin(ctx, remote)
			}
			if email == "" {
				var err error
				if email, err = readLine("Email: ", "SMUGGLE_EMAIL"); err != nil {
					return err
				}
			}
			if register {
				return doRegister(ctx, remote, email)
			}
			password, err := readPassword("Password: ", "SMUGGLE_PASSWORD", false)
			if err != nil {
				return err
			}
			token, err := api.Login(ctx, remote, email, password)
			if err != nil {
				return err
			}
			if err := saveToken(remote, token); err != nil {
				return err
			}
			fmt.Printf("Logged in to %s\n", remote)
			// Check if username is set; if not, prompt.
			if me, pubKey, err := api.GetMe(ctx, remote, token); err == nil && me == "" {
				fmt.Println("Your account has no username yet.")
				username, _ := readLine("Choose a username (3-30 chars, lowercase): ", "SMUGGLE_USERNAME")
				if username != "" {
					if err := api.UpdateProfile(ctx, remote, token, username, pubKey); err != nil {
						fmt.Println("Warning: could not set username:", err)
					} else {
						fmt.Println("Username set to:", username)
					}
				}
			}
			// Hint to unlock if decryption isn't available yet on this device.
			if ks, err := keystore.Open(); err == nil {
				if _, ok, _ := ks.Get(keystore.AccountKeyKey(remote)); !ok {
					fmt.Println("To unlock your files on this device, run: smuggle unlock")
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	cmd.Flags().StringVar(&email, "email", "", "account email (or SMUGGLE_EMAIL)")
	cmd.Flags().BoolVar(&register, "register", false, "create a new account")
	cmd.Flags().BoolVar(&browser, "browser", false, "log in via your web browser (device flow)")
	return cmd
}

// doBrowserLogin authenticates via the browser device flow and caches the token
// (auth only — decryption still needs `smuggle unlock`).
func doBrowserLogin(ctx context.Context, remote string) error {
	token, err := deviceauth.RunDeviceLogin(ctx, remote, true, func(m string) { fmt.Println(m) })
	if err != nil {
		return err
	}
	if err := saveToken(remote, token); err != nil {
		return err
	}
	fmt.Printf("Logged in to %s\n", remote)
	// Check if username is set; if not, prompt.
	if me, pubKey, err := api.GetMe(ctx, remote, token); err == nil && me == "" {
		fmt.Println("Your account has no username yet.")
		username, _ := readLine("Choose a username (3-30 chars, lowercase): ", "SMUGGLE_USERNAME")
		if username != "" {
			if err := api.UpdateProfile(ctx, remote, token, username, pubKey); err != nil {
				fmt.Println("Warning: could not set username:", err)
			} else {
				fmt.Println("Username set to:", username)
			}
		}
	}
	if ks, err := keystore.Open(); err == nil {
		if _, ok, _ := ks.Get(keystore.AccountKeyKey(remote)); !ok {
			fmt.Println("To unlock your files on this device, run: smuggle unlock")
		}
	}
	return nil
}

func b64(b []byte) string { return base64Std(b) }

func doRegister(ctx context.Context, remote, email string) error {
	username, err := readLine("Username (lowercase, 3-30 chars): ", "SMUGGLE_USERNAME")
	if err != nil {
		return err
	}

	password, err := readPassword("Choose a password: ", "SMUGGLE_PASSWORD", true)
	if err != nil {
		return err
	}
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}

	// Generate the account key and a 256-bit recovery key that wraps it. The
	// password is only an auth credential — it never touches the keys.
	accountKey, err := crypto.GenerateKey()
	if err != nil {
		return err
	}
	recoveryKey, err := crypto.GenerateRecoveryKey()
	if err != nil {
		return err
	}
	recoverySalt, _ := crypto.NewSalt()
	recoveryAuth, recoveryWrap, err := crypto.DeriveRecovery(recoveryKey, recoverySalt)
	if err != nil {
		return err
	}
	wrappedAccount, err := crypto.Seal(recoveryWrap, accountKey)
	if err != nil {
		return err
	}

	// Derive the X25519 public key from the account key for ECIES invite wrapping.
	pubKey, _, err := crypto.X25519KeypairFromAccountKey(accountKey)
	if err != nil {
		return err
	}

	token, err := api.Register(ctx, remote, api.RegisterReq{
		Email:                email,
		Username:             username,
		Password:             password,
		RecoverySaltB64:      b64(recoverySalt),
		RecoveryVerifier:     b64(recoveryAuth),
		WrappedAccountKeyB64: b64(wrappedAccount),
		PublicKeyB64:         b64(pubKey),
	})
	if err != nil {
		return err
	}
	if err := saveSession(remote, token, accountKey); err != nil {
		return err
	}

	fmt.Printf("Account created and logged in to %s\n", remote)
	fmt.Println("\n┌─ RECOVERY KEY (shown once) ─────────────────────────────")
	fmt.Printf("│  %s\n", recoveryKey)
	fmt.Println("└─────────────────────────────────────────────────────────")
	fmt.Println("Save it in your password manager. You'll need it to unlock smuggle on")
	fmt.Println("each new device (smuggle unlock), and to reset a forgotten password.")
	return nil
}

func logoutCmd() *cobra.Command {
	var remote string
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove this device's stored token and account key",
		RunE: func(cmd *cobra.Command, args []string) error {
			ks, err := keystore.Open()
			if err != nil {
				return err
			}
			_ = ks.Delete(keystore.TokenKey(remote))
			_ = ks.Delete(keystore.AccountKeyKey(remote))
			fmt.Printf("Logged out of %s\n", remote)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}
