"use client";

import { createContext, useContext } from "react";
import type { ComponentPropsWithoutRef } from "react";
import {
  Controller,
  type ControllerProps,
  type FieldPath,
  type FieldValues,
  FormProvider,
  useFormContext,
} from "react-hook-form";
import { cn } from "../lib/utils";
import { Label } from "./label";

export const Form = FormProvider;

interface FormFieldContextValue {
  name: string;
}

const FormFieldContext = createContext<FormFieldContextValue>({} as FormFieldContextValue);

export function FormField<
  TFieldValues extends FieldValues = FieldValues,
  TName extends FieldPath<TFieldValues> = FieldPath<TFieldValues>,
>(props: ControllerProps<TFieldValues, TName>) {
  return (
    <FormFieldContext.Provider value={{ name: props.name }}>
      <Controller {...props} />
    </FormFieldContext.Provider>
  );
}

const FormItemContext = createContext<{ id: string }>({ id: "" });

export function FormItem({ className, ...props }: ComponentPropsWithoutRef<"div">) {
  // ponytail: stable random id — replace with useId() in React 18+ app layer if needed
  const id = String(Math.random()).slice(2, 10);
  return (
    <FormItemContext.Provider value={{ id }}>
      <div className={cn("space-y-2", className)} {...props} />
    </FormItemContext.Provider>
  );
}

export function FormLabel({ className, ...props }: ComponentPropsWithoutRef<typeof Label>) {
  const { name } = useContext(FormFieldContext);
  const { id } = useContext(FormItemContext);
  const { formState } = useFormContext();
  const error = formState.errors[name];

  return <Label className={cn(error && "text-destructive", className)} htmlFor={id} {...props} />;
}

export function FormControl({ ...props }: ComponentPropsWithoutRef<"div">) {
  const { id } = useContext(FormItemContext);
  const { name } = useContext(FormFieldContext);
  const { formState } = useFormContext();
  const error = formState.errors[name];

  return (
    <div
      id={id}
      aria-invalid={!!error}
      aria-describedby={error ? `${id}-error` : undefined}
      {...props}
    />
  );
}

export function FormDescription({ className, ...props }: ComponentPropsWithoutRef<"p">) {
  const { id } = useContext(FormItemContext);
  return (
    <p
      id={`${id}-description`}
      className={cn("text-xs text-muted-foreground", className)}
      {...props}
    />
  );
}

export function FormMessage({ className, children, ...props }: ComponentPropsWithoutRef<"p">) {
  const { name } = useContext(FormFieldContext);
  const { id } = useContext(FormItemContext);
  const { formState } = useFormContext();
  const error = formState.errors[name];
  const body = error ? String(error?.message ?? "Invalid input") : children;

  if (!body) return null;

  return (
    <p
      id={`${id}-error`}
      role="alert"
      className={cn("text-xs font-medium text-destructive", className)}
      {...props}
    >
      {body}
    </p>
  );
}
