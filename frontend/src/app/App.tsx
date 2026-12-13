import "./styles";

import { BudgetPage } from "@/pages/budget";
import { LandingPage } from "@/pages/landing";
import { GoalsPage } from "@/pages/goals";
import { LoginPage, RegisterPage } from "@/pages/sign-in";
import { ProfilePage } from "@/pages/profile";

import { Header } from "@widgets/header";
import { Footer } from "@/widgets/footer";

import { BrowserRouter, Route, Routes } from "react-router-dom";
import { QueryClientProvider } from "@tanstack/react-query";
import { queryClient } from "@shared/api/queryClient";
import { RequireAuth } from "@features/auth/ui/RequireAuth";

function App() {
  return (
    <>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <div className="app">
            <Header />
            <main className="app-main">
              <Routes>
                <Route path="/" element={<LandingPage />} />
                <Route path="/register" element={<RegisterPage />} />
                <Route path="/login" element={<LoginPage />} />
                <Route element={<RequireAuth />}>
                  <Route path="/goals" element={<GoalsPage />} />
                  <Route path="/budget" element={<BudgetPage />} />
                  <Route path="/profile" element={<ProfilePage />} />
                </Route>
              </Routes>
            </main>
            <Footer />
          </div>
        </BrowserRouter>
      </QueryClientProvider>
    </>
  );
}

export default App;
