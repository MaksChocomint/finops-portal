import { useState } from "react";
import {
  DEFAULT_LOGIN_EMAIL,
  DEFAULT_LOGIN_PASSWORD,
} from "@/pages/dashboard/model/constants";

export function useLoginFormState() {
  const [loading, setLoading] = useState(false);
  const [email, setEmail] = useState(DEFAULT_LOGIN_EMAIL);
  const [password, setPassword] = useState(DEFAULT_LOGIN_PASSWORD);

  return {
    loading,
    setLoading,
    email,
    setEmail,
    password,
    setPassword,
  };
}
