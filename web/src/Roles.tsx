import { useQueryClient } from "@tanstack/react-query";
import { getStaffQueryKey } from "./api.gen";
import Configuration from "./Configuration";
import { useState } from "react";
import { useRoles, saveRole, type Role } from "./api.gen";

const empty: Role = {
  id: 0,
  name: "",
  active: true,
  privileged: false,
  version: 0,
  permissions: [],
};

export default function Roles() {
  const { data, refetch } = useRoles();
  const cache = useQueryClient();
  const [role, setRole] = useState(empty);
  const [message, setMessage] = useState("");
  if (data?.status !== 200) return <p>Loading roles…</p>;
  const access = data.data;
  return (
    <section>
      <h2>Application Admin</h2>
      <Configuration />
      <nav>
        {access.roles.map((item) => (
          <button key={item.id} onClick={() => setRole(item)}>
            {item.name}
            {!item.active && " (inactive)"}
          </button>
        ))}
        <button onClick={() => setRole(empty)}>New role</button>
      </nav>
      <form
        onSubmit={async (event) => {
          event.preventDefault();
          try {
            const response = await saveRole(role);
            if (response.status !== 204) throw new Error();
            await refetch();
            await cache.invalidateQueries({ queryKey: getStaffQueryKey() });
            setRole(empty);
            setMessage("Role saved.");
          } catch {
            setMessage("Could not save. Check the name and reload before retrying.");
          }
        }}
      >
        <fieldset disabled={role.privileged}>
          <legend>Role permissions</legend>
          <label>
            Name{" "}
            <input
              required
              value={role.name}
              onChange={(e) => setRole({ ...role, name: e.target.value })}
            />
          </label>
          <label>
            <input
              type="checkbox"
              checked={role.active}
              onChange={(e) => setRole({ ...role, active: e.target.checked })}
            />{" "}
            Active
          </label>
          <div className="permissions">
            {access.permissions.map((permission) => (
              <label key={permission}>
                <input
                  type="checkbox"
                  checked={role.permissions.includes(permission)}
                  onChange={(e) =>
                    setRole({
                      ...role,
                      permissions: e.target.checked
                        ? [...role.permissions, permission]
                        : role.permissions.filter((p) => p !== permission),
                    })
                  }
                />{" "}
                {permission}
              </label>
            ))}
          </div>
          <button>Save role</button>
        </fieldset>
        <p role="status">{message}</p>
      </form>
    </section>
  );
}
