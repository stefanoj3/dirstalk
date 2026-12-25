package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stefanoj3/dirstalk/pkg/common/test"
	"github.com/stretchr/testify/assert"
)

func TestScanConfigFromCmdShouldErrWhenAFlagCannotBeRead(t *testing.T) {
	scanFlags := []string{
		flagScanDictionary,
		flagScanDictionaryGetTimeout,
		flagScanHTTPMethods,
		flagScanHTTPStatusesToIgnore,
		flagScanThreads,
		flagScanHTTPTimeout,
		flagScanHTTPCacheRequests,
		flagScanScanDepth,
		flagScanSocks5Host,
		flagScanUserAgent,
		flagScanCookieJar,
		flagScanCookie,
		flagScanHeader,
		flagScanResultOutput,
		flagShouldSkipSSLCertificatesValidation,
		flagShouldEnableLegacyTLSCiphers,
		flagIgnore20xWithEmptyBody,
	}

	// Only the flags whose value is read with an error check: the others are
	// accessed directly and cannot be missing from the scan command.
	flagsThatCanFail := []string{
		flagScanDictionaryGetTimeout,
		flagScanHTTPMethods,
		flagScanHTTPStatusesToIgnore,
		flagScanThreads,
		flagScanHTTPTimeout,
		flagScanHTTPCacheRequests,
		flagScanScanDepth,
		flagScanCookieJar,
		flagScanCookie,
		flagScanHeader,
		flagShouldSkipSSLCertificatesValidation,
		flagShouldEnableLegacyTLSCiphers,
		flagIgnore20xWithEmptyBody,
	}

	for _, missingFlag := range flagsThatCanFail {
		t.Run(missingFlag, func(t *testing.T) {
			logger, _ := test.NewLogger()

			scanCmd := NewScanCommand(logger)

			// a copy of the scan command having every flag but the one under test
			cmd := &cobra.Command{}

			for _, name := range scanFlags {
				if name == missingFlag {
					continue
				}

				cmd.Flags().AddFlag(scanCmd.Flags().Lookup(name))
			}

			c, err := scanConfigFromCmd(cmd)
			assert.Error(t, err)
			assert.Nil(t, c)

			assert.Contains(t, err.Error(), "failed to read "+missingFlag)
		})
	}
}
