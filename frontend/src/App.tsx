import React from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate, Outlet } from 'react-router-dom';
import { AuthProvider, useAuth } from './context/AuthContext';
import Layout from './components/Layout';
import Login from './pages/Login';
import ChatInterface from './pages/ChatInterface';
import AdminDashboard from './pages/AdminDashboard';
import Lessons from './pages/Lessons';
import 'katex/dist/katex.min.css';
import AdminFeedback from './pages/AdminFeedback';
import StudentManagement from './pages/StudentManagement';

// --- Component bảo vệ Route ---
const Protectedroute = () => {
  const { user, loading } = useAuth();

  if (loading) {
    return <div className="h-screen w-screen flex items-center justify-center">Loading...</div>;
  }

  // go to login page ì not login
  return user ? <Outlet /> : <Navigate to="/login" replace />;
};

const App: React.FC = () => {
  return (
    <Router>
      <AuthProvider>
        <Routes>
          {/* Public Route */}
          <Route path="/login" element={<Login />} />

          {/* Private route require login */}
          <Route element={<Protectedroute />}>
            <Route path="/" element={<Layout />}>
              <Route index element={<Navigate to="/chat" replace />} />
              <Route path="chat" element={<ChatInterface />} />
              <Route path="lessons" element={<Lessons />} />
              <Route path="admin" element={<AdminDashboard />} />
              <Route path="admin/feedback" element={<AdminFeedback />} />
              <Route path="class" element={<StudentManagement />} />
            </Route>
          </Route>

          {/* not found url */}
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </AuthProvider>
    </Router>
  );
};

export default App;