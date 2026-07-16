import * as React from "react"
import { cn } from "@/lib/utils"
import { Check } from "lucide-react"

interface CheckboxProps extends Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, "onChange"> {
  checked?: boolean
  onCheckedChange?: (checked: boolean) => void
  label?: string
}

const Checkbox = React.forwardRef<HTMLButtonElement, CheckboxProps>(
  ({ className, checked = false, onCheckedChange, label, id, ...props }, ref) => {
    const checkboxId = id || React.useId()
    return (
      <div className="flex items-center gap-2">
        <button
          type="button"
          role="checkbox"
          aria-checked={checked}
          ref={ref}
          id={checkboxId}
          className={cn(
            "peer h-4 w-4 shrink-0 rounded border border-gray-300 transition-colors",
            "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-purple-500 focus-visible:ring-offset-2",
            "disabled:cursor-not-allowed disabled:opacity-50",
            checked ? "bg-purple-600 border-purple-600 text-white" : "bg-white",
            className
          )}
          onClick={() => onCheckedChange?.(!checked)}
          {...props}
        >
          {checked && <Check className="h-3 w-3" />}
        </button>
        {label && (
          <label htmlFor={checkboxId} className="text-sm text-gray-700 cursor-pointer">
            {label}
          </label>
        )}
      </div>
    )
  }
)
Checkbox.displayName = "Checkbox"

export { Checkbox }
