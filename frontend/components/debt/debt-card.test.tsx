import { render, screen } from "@testing-library/react";
import { DebtCard } from "./debt-card";
import type { DebtAccount } from "@/lib/types";

// Mock next/link
jest.mock("next/link", () => ({
  __esModule: true,
  default: ({ children, href }: { children: React.ReactNode; href: string }) => (
    <a href={href}>{children}</a>
  ),
}));

const mockAccount: DebtAccount = {
  id: "test-id-1",
  user_id: "user-1",
  name: "Chase Freedom Unlimited",
  account_type: "credit_card",
  institution: "Chase",
  current_balance: 8400,
  original_balance: 10000,
  apr: 0.2499,
  minimum_payment: 250,
  due_date_day: 15,
  is_active: true,
  created_at: "2024-01-01T00:00:00Z",
  updated_at: "2024-01-01T00:00:00Z",
};

describe("DebtCard", () => {
  it("renders account name", () => {
    render(<DebtCard account={mockAccount} />);
    expect(screen.getByText("Chase Freedom Unlimited")).toBeInTheDocument();
  });

  it("renders institution name", () => {
    render(<DebtCard account={mockAccount} />);
    expect(screen.getByText("Chase")).toBeInTheDocument();
  });

  it("renders current balance formatted as currency", () => {
    render(<DebtCard account={mockAccount} />);
    expect(screen.getByText("$8,400.00")).toBeInTheDocument();
  });

  it("renders APR", () => {
    render(<DebtCard account={mockAccount} />);
    expect(screen.getByText("24.99%")).toBeInTheDocument();
  });

  it("renders minimum payment", () => {
    render(<DebtCard account={mockAccount} />);
    expect(screen.getByText(/250\.00\/mo/)).toBeInTheDocument();
  });

  it("renders account type badge", () => {
    render(<DebtCard account={mockAccount} />);
    expect(screen.getByText("Credit Card")).toBeInTheDocument();
  });

  it("links to account detail page", () => {
    render(<DebtCard account={mockAccount} />);
    const link = screen.getByRole("link");
    expect(link).toHaveAttribute("href", `/accounts/${mockAccount.id}`);
  });
});
