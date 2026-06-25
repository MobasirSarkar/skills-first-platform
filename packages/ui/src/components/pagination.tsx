import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  MoreHorizontal,
} from "lucide-react";
import type { ComponentPropsWithoutRef } from "react";
import { cn } from "../lib/utils";
import { Button } from "./button";

export function Pagination({ className, ...props }: ComponentPropsWithoutRef<"nav">) {
  return (
    <nav
      aria-label="pagination"
      className={cn("mx-auto flex w-full justify-center", className)}
      {...props}
    />
  );
}

export function PaginationContent({ className, ...props }: ComponentPropsWithoutRef<"ul">) {
  return <ul className={cn("flex flex-row items-center gap-1", className)} {...props} />;
}

export function PaginationItem({ ...props }: ComponentPropsWithoutRef<"li">) {
  return <li {...props} />;
}

interface PaginationControlProps {
  onClick: () => void;
  disabled?: boolean;
}

export function PaginationFirst({ onClick, disabled }: PaginationControlProps) {
  return (
    <PaginationItem>
      <Button
        variant="outline"
        size="icon"
        onClick={onClick}
        disabled={disabled}
        aria-label="Go to first page"
      >
        <ChevronsLeft className="h-4 w-4" />
      </Button>
    </PaginationItem>
  );
}

export function PaginationPrevious({ onClick, disabled }: PaginationControlProps) {
  return (
    <PaginationItem>
      <Button
        variant="outline"
        size="icon"
        onClick={onClick}
        disabled={disabled}
        aria-label="Go to previous page"
      >
        <ChevronLeft className="h-4 w-4" />
      </Button>
    </PaginationItem>
  );
}

export function PaginationNext({ onClick, disabled }: PaginationControlProps) {
  return (
    <PaginationItem>
      <Button
        variant="outline"
        size="icon"
        onClick={onClick}
        disabled={disabled}
        aria-label="Go to next page"
      >
        <ChevronRight className="h-4 w-4" />
      </Button>
    </PaginationItem>
  );
}

export function PaginationLast({ onClick, disabled }: PaginationControlProps) {
  return (
    <PaginationItem>
      <Button
        variant="outline"
        size="icon"
        onClick={onClick}
        disabled={disabled}
        aria-label="Go to last page"
      >
        <ChevronsRight className="h-4 w-4" />
      </Button>
    </PaginationItem>
  );
}

export function PaginationEllipsis({ className, ...props }: ComponentPropsWithoutRef<"span">) {
  return (
    <span
      aria-hidden
      className={cn("flex h-9 w-9 items-center justify-center", className)}
      {...props}
    >
      <MoreHorizontal className="h-4 w-4" />
      <span className="sr-only">More pages</span>
    </span>
  );
}

/** Convenience component — full pagination row for TanStack Table. */
export interface DataTablePaginationRowProps {
  pageIndex: number;
  pageCount: number;
  canPreviousPage: boolean;
  canNextPage: boolean;
  onFirstPage: () => void;
  onPreviousPage: () => void;
  onNextPage: () => void;
  onLastPage: () => void;
  totalRows: number;
}

export function DataTablePaginationRow({
  pageIndex,
  pageCount,
  canPreviousPage,
  canNextPage,
  onFirstPage,
  onPreviousPage,
  onNextPage,
  onLastPage,
  totalRows,
}: DataTablePaginationRowProps) {
  return (
    <div className="flex items-center justify-between px-2 py-3">
      <p className="text-sm text-muted-foreground">
        {totalRows} row{totalRows !== 1 ? "s" : ""}
      </p>
      <div className="flex items-center gap-2">
        <p className="text-sm text-muted-foreground">
          Page {pageIndex + 1} of {pageCount}
        </p>
        <Pagination>
          <PaginationContent>
            <PaginationFirst onClick={onFirstPage} disabled={!canPreviousPage} />
            <PaginationPrevious onClick={onPreviousPage} disabled={!canPreviousPage} />
            <PaginationNext onClick={onNextPage} disabled={!canNextPage} />
            <PaginationLast onClick={onLastPage} disabled={!canNextPage} />
          </PaginationContent>
        </Pagination>
      </div>
    </div>
  );
}
