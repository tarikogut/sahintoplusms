import * as React from "react"
import { cn } from "@/lib/utils"
import { Check } from "lucide-react"

interface RadioGroupProps {
  value?: string
  onValueChange?: (value: string) => void
  children: React.ReactNode
  className?: string
}

function RadioGroup({ value, onValueChange, children, className }: RadioGroupProps) {
  return (
    <div role="radiogroup" className={cn("grid gap-2", className)}>
      {React.Children.map(children, (child) => {
        if (React.isValidElement(child)) {
          return React.cloneElement(child as React.ReactElement<{ groupValue?: string; onValueChange?: (v: string) => void }>, {
            groupValue: value,
            onValueChange,
          })
        }
        return child
      })}
    </div>
  )
}

interface RadioGroupItemProps extends Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, "onChange"> {
  value: string
  groupValue?: string
  onValueChange?: (value: string) => void
  label?: string
}

const RadioGroupItem = React.forwardRef<HTMLButtonElement, RadioGroupItemProps>(
  ({ className, value: itemValue, groupValue, onValueChange, label, id, ...props }, ref) => {
    const isSelected = groupValue === itemValue
    const radioId = id || React.useId()
    return (
      <div className="flex items-center gap-2">
        <button
          type="button"
          role="radio"
          aria-checked={isSelected}
          ref={ref}
          id={radioId}
          className={cn(
            "peer h-4 w-4 shrink-0 rounded-full border border-gray-300 transition-colors",
            "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-purple-500 focus-visible:ring-offset-2",
            "disabled:cursor-not-allowed disabled:opacity-50",
            isSelected ? "border-purple-600 bg-purple-600" : "bg-white",
            className
          )}
          onClick={() => onValueChange?.(itemValue)}
          {...props}
        >
          {isSelected && (
            <div className="flex items-center justify-center">
              <Check className="h-3 w-3 text-white" />
            </div>
          )}
        </button>
        {label && (
          <label htmlFor={radioId} className="text-sm text-gray-700 cursor-pointer">
            {label}
          </label>
        )}
      </div>
    )
  }
)
RadioGroupItem.displayName = "RadioGroupItem"

export { RadioGroup, RadioGroupItem }
