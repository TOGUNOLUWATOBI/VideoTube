import React, { useEffect } from "react";
import { useSearchParams } from "react-router-dom";

export default function OAuthCallback() {
  const [searchParams] = useSearchParams();

  useEffect(() => {
    // Extract code and state from URL parameters
    const code = searchParams.get('code');
    const state = searchParams.get('state');
    const error = searchParams.get('error');

    if (error) {
      // If there's an error, send it to the parent window
      if (window.opener) {
        window.opener.postMessage(
          { type: 'oauth-error', error },
          window.location.origin
        );
      }
      window.close();
      return;
    }

    if (code && state) {
      // Send the code and state back to the parent window
      if (window.opener) {
        window.opener.postMessage(
          { type: 'oauth-callback', code, state },
          window.location.origin
        );
      }
      // Close this popup window
      window.close();
    }
  }, [searchParams]);

  return (
    <div style={{
      display: 'flex',
      justifyContent: 'center',
      alignItems: 'center',
      height: '100vh',
      fontFamily: 'Arial, sans-serif'
    }}>
      <div style={{ textAlign: 'center' }}>
        <h2>Processing login...</h2>
        <p>Please wait while we complete your authentication.</p>
      </div>
    </div>
  );
}

