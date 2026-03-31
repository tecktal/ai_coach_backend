UPDATE users SET email_verified = true WHERE email IS NULL OR role = 'teacher';
