import { useNavigate, Link, NavLink } from "react-router-dom";
import "./navBar.css";

export default function NavBar() {
  const navigate = useNavigate();

  const navItems = [
    { label: "Feed", path: "/feed" },
    { label: "Chat", path: "/chat" },
    { label: "Notifications", path: "/notifications" },
    { label: "Profile", path: "/profile" },
  ];

  return (
    <header className="navbar">
      <Link to="/feed" className="navbar-logo">
        Social Media App
      </Link>

      <div className="navbar-search">
        <input
          type="text"
          placeholder="Search people"
          onKeyDown={(e) => {
            if (e.key === "Enter" && e.target.value.trim()) {
              navigate(`/search?q=${encodeURIComponent(e.target.value.trim())}`);
            }
          }}
        />
      </div>

      <nav className="navbar-nav">
        {navItems.map((item) => (
          <NavLink
            key={item.path}
            to={item.path}
            className={({ isActive }) =>
              `navbar-item ${isActive ? "active" : ""}`
            }
          >
            {item.label}
          </NavLink>
        ))}
      </nav>
    </header>
  );
}